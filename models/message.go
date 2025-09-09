package models

import (
	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	Content string
	SenderID int
	Sender User
	ChatID int
	Chat Chat
}
