package message

import (
	"context"
	"distributedwebsocket/app/redis"
	"distributedwebsocket/app/user"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"sync"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

type Command uint

const (
	ConnectedUsers Command = 1
	Message                = 2
	CurrentUser            = 3
	Disconnect             = 4
)

const messageChannelName = "messages"

type InstanceMessage struct {
	InstanceId string    `json:"instanceId"`
	Message    WsMessage `json:"message"`
}

type WsMessage struct {
	Command Command `json:"command,omitempty"`
	Data    any     `json:"data,omitempty"`
}

type UserMessage struct {
	CurrentUser user.User `json:"user,omitempty"`
	Message     string    `json:"message,omitempty"`
}

func InitMessageStream(ctx context.Context) error {
	if redis.Client == nil {
		return errors.New("redis client not initialized")
	}

	go handleRedisMessages(ctx)

	return nil
}

func broadcastUserMessage(ctx context.Context, message InstanceMessage, senderId uint) {
	// to outside
	if message.InstanceId == InstanceId() {
		sendRedisMessage(ctx, message.Message)
	}

	for _, userSession := range user.Users {
		if userSession.User.Id == senderId {
			continue
		}

		conn := userSession.Conn
		sendWsMessage(conn, message.Message)
	}
}

func sendRedisMessage(ctx context.Context, message WsMessage) {
	jsonData, err := json.Marshal(InstanceMessage{
		InstanceId: InstanceId(),
		Message:    message,
	})
	if err != nil {
		slog.Error(err.Error())
		return
	}

	err = redis.Client.Publish(context.Background(), messageChannelName, jsonData).Err()
	if err != nil {
		slog.Error(err.Error())
	}
}

func handleRedisMessages(ctx context.Context) {
	pubsub := redis.Client.Subscribe(context.Background(), messageChannelName)

	for msg := range pubsub.Channel() {
		message := InstanceMessage{}
		err := json.Unmarshal([]byte(msg.Payload), &message)
		if err != nil {
			slog.Error(err.Error())
			return
		}

		// ignore current instance message
		if message.InstanceId != InstanceId() {
			broadcastUserMessage(ctx, message, 0)
		}
	}
}

func HandleWsConnection(appCtx context.Context, conn net.Conn) {
	wg := appCtx.Value("wg").(*sync.WaitGroup)

	currentUser, err := user.ConnectAvailableUser(conn)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	connCtx, cancel := context.WithCancel(appCtx)

	wg.Add(1)
	go user.ExtendUserNameLifetime(connCtx, appCtx, currentUser)

	defer func() {
		cancel()

		user.ReturnAvailableUser(currentUser)
		broadcastUserMessage(appCtx, InstanceMessage{
			InstanceId: InstanceId(),
			Message: WsMessage{
				Command: Disconnect,
				Data:    currentUser,
			},
		}, currentUser.Id)
		wg.Done()
	}()

	sendWsMessage(conn, WsMessage{
		Command: CurrentUser,
		Data:    currentUser,
	})

	sendWsMessage(conn, WsMessage{
		Command: ConnectedUsers,
		Data:    user.GetConnectedUsers(),
	})
	broadcastUserMessage(appCtx, InstanceMessage{
		InstanceId: InstanceId(),
		Message: WsMessage{
			Command: ConnectedUsers,
			Data:    []user.User{currentUser},
		},
	}, currentUser.Id)

	for {
		msg, op, err := wsutil.ReadClientData(conn)
		if err != nil {
			return
		}

		if op == ws.OpText {
			message := UserMessage{}
			err = json.Unmarshal(msg, &message)
			if err != nil {
				slog.Error(err.Error())
				return
			}

			message.CurrentUser = currentUser
			broadcastUserMessage(appCtx, InstanceMessage{
				InstanceId: InstanceId(),
				Message: WsMessage{
					Command: Message,
					Data:    message,
				},
			}, currentUser.Id)
		}
	}

}

func sendWsMessage(conn net.Conn, message WsMessage) {
	jsonData, err := json.Marshal(message)
	if err != nil {
		slog.Error(err.Error())
		return
	}

	err = wsutil.WriteServerText(conn, jsonData)
	if err != nil {
		slog.Error(err.Error())
	}
}
