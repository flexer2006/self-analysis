package main

import "time"

type Goroutine struct {
	ID         string    `bson:"_id"`
	Function   string    `bson:"function"`
	State      string    `bson:"state"`
	WaitReason string    `bson:"wait_reason,omitempty"`
	CreatedAt  time.Time `bson:"created_at"`
}
