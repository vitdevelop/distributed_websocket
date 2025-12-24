package message

import "github.com/google/uuid"

var instanceID = uuid.New().String()

func InstanceId() string {
	return instanceID
}
