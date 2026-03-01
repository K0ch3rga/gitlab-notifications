package entity

import "time"

type User struct {
	Token        string
	ChatId       int64
	Description  string
	CreationDate time.Time
}
