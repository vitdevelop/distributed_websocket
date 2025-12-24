package user

import (
	"context"
	"distributedwebsocket/app/redis"
	"encoding/json"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"time"

	redisLib "github.com/redis/go-redis/v9"
)

const checkAndSetScript = `
-- ARGV[1] is the TTL (Expiration in seconds)
-- The rest of ARGV are the keys to check
local ttl = ARGV[1]

for i = 2, #ARGV do
    local key = ARGV[i]
    -- Check if the key exists
    if redis.call("EXISTS", key) == 0 then
        -- Key doesn't exist, so create it with a placeholder value
        -- Using SETEX to set value and expiration atomically
        redis.call("SETEX", key, ttl, "created")
        return key
    end
end

-- If all keys exist, return nil
return nil
`

type User struct {
	Id    uint   `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Image string `json:"image,omitempty"`
}

type Session struct {
	User User
	Conn net.Conn
}

type InstanceUsers struct {
	InstanceName string `json:"instanceName"`
	Users        []User `json:"users"`
}

var userImages map[string]string
var scriptArgs []interface{}
var Users = make(map[uint]Session)
var mutex sync.Mutex

func init() {
	userImages = make(map[string]string)

	userImages["Black Widow"] = "/heroes/black_widow.jpg"
	userImages["Captain America"] = "/heroes/captain_america.jpg"
	userImages["Cyclop"] = "/heroes/cyclop.jpg"
	userImages["Daredevil"] = "/heroes/daredevil.png"
	userImages["Deadpool"] = "/heroes/deadpool.png"
	userImages["Doctor Strange"] = "/heroes/doctor_strange.jpg"
	userImages["Drax"] = "/heroes/drax.png"
	userImages["Gamora"] = "/heroes/gamora.jpg"
	userImages["Ghost Rider"] = "/heroes/ghost_rider.jpg"
	userImages["Groot"] = "/heroes/groot.png"
	userImages["Hawkeye"] = "/heroes/hawkeye.png"
	userImages["Heimdall"] = "/heroes/heimdall.jpg"
	userImages["Hulk"] = "/heroes/hulk.png"
	userImages["Iceman"] = "/heroes/iceman.jpg"
	userImages["Iron Man"] = "/heroes/iron_man.jpg"
	userImages["Jean Grey"] = "/heroes/jean_grey.jpg"
	userImages["Nick Fury"] = "/heroes/nick_fury.png"
	userImages["Professor X"] = "/heroes/professor_x.jpg"
	userImages["Rocket"] = "/heroes/rocket.png"
	userImages["Rogue"] = "/heroes/rogue.png"
	userImages["Spiderman"] = "/heroes/spiderman.png"
	userImages["Star Lord"] = "/heroes/star_lord.jpg"
	userImages["Storm"] = "/heroes/storm.png"
	userImages["Thor"] = "/heroes/thor.jpg"
	userImages["Vision"] = "/heroes/vision.jpg"
	userImages["Wolverine"] = "/heroes/wolverine.jpg"

	scriptArgs = make([]interface{}, 0, len(userImages)+1)
	scriptArgs = append(scriptArgs, "60") // timeout
	for name := range userImages {
		scriptArgs = append(scriptArgs, name)
	}
}

func ConnectAvailableUser(conn net.Conn) (User, error) {
	var user User

	// TODO: restore ignored variable
	// result variable is renamed to _
	_, err := redis.Client.Eval(context.Background(), checkAndSetScript, []string{}, scriptArgs...).Result()
	if err != nil {
		return User{}, err
	}

	// TODO: get user data using reserved name, otherwise use default
	// result has string type if successful, otherwise nil
	// default user name: "Mystique"
	// default user image: "/heroes/mystique.jpg"

	userId, err := redis.Client.Incr(context.Background(), "userSequence").Result()
	if err != nil {
		return user, err
	}
	user.Id = uint(userId)

	userJson, err := json.Marshal(user)
	if err != nil {
		return user, err
	}
	opt := redisLib.HSetEXOptions{
		Condition:      redisLib.HSetEXFNX,
		ExpirationType: redisLib.HSetEXExpirationEX,
		ExpirationVal:  60,
	}
	redis.Client.HSetEXWithArgs(context.Background(), "users", &opt, strconv.FormatUint(uint64(user.Id), 10), string(userJson))

	mutex.Lock()
	Users[user.Id] = Session{
		User: user,
		Conn: conn,
	}
	mutex.Unlock()

	return user, nil
}

func ReturnAvailableUser(user User) {
	redis.Client.HDel(context.Background(), "users", strconv.FormatUint(uint64(user.Id), 10))

	mutex.Lock()
	delete(Users, user.Id)
	mutex.Unlock()
}

func GetConnectedUsers() []User {
	encodedUsers, err := redis.Client.HGetAll(context.Background(), "users").Result()
	if err != nil {
		return []User{}
	}

	decodedUsers := make([]User, 0, len(encodedUsers))
	for _, encodedUser := range encodedUsers {
		user := User{}

		err = json.Unmarshal([]byte(encodedUser), &user)
		if err != nil {
			slog.Error(err.Error())
			continue
		}

		decodedUsers = append(decodedUsers, user)
	}
	return decodedUsers
}

func ExtendUserNameLifetime(connCtx, appCtx context.Context, user User) {
	wg := appCtx.Value("wg").(*sync.WaitGroup)
	defer wg.Done()

	deleteUsername := func() {
		err := redis.Client.Del(context.Background(), user.Name).Err()
		if err != nil {
			slog.Error(err.Error())
		}
	}
	for {
		select {
		case <-appCtx.Done():
			deleteUsername()
			return
		case <-connCtx.Done():
			deleteUsername()
			return
		case <-time.After(50 * time.Second):
			err := redis.Client.SetEx(context.Background(), user.Name, "", 60*time.Second).Err()
			if err != nil {
				slog.Error(err.Error())
			}

			err = redis.Client.HExpire(context.Background(), "users", 60*time.Second, strconv.FormatUint(uint64(user.Id), 10)).Err()
			if err != nil {
				slog.Error(err.Error())
			}
		}
	}
}

func ShutDownConnections(ctx context.Context) {
	wg := ctx.Value("wg").(*sync.WaitGroup)
	defer wg.Done()

	<-ctx.Done()

	mutex.Lock()
	connections := make([]net.Conn, 0, len(Users))
	for _, user := range Users {
		connections = append(connections, user.Conn)
	}
	mutex.Unlock()

	for _, conn := range connections {
		conn.Close()
	}
}
