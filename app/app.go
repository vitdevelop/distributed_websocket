package app

import (
	"context"
	"distributedwebsocket/app/message"
	"distributedwebsocket/app/redis"
	"distributedwebsocket/app/server"
	"distributedwebsocket/app/user"
	"sync"
)

func Init(ctx context.Context) (*server.Server, error) {
	err := redis.Init(ctx)
	if err != nil {
		return nil, err
	}

	err = message.InitMessageStream(ctx)
	if err != nil {
		return nil, err
	}

	srv := server.NewServer(ctx)
	srv.Run()

	wg := ctx.Value("wg").(*sync.WaitGroup)
	wg.Add(1)
	go user.ShutDownConnections(ctx)

	return srv, nil
}
