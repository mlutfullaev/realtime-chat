package models

import "gorm.io/gorm"

type Chat struct {
	gorm.Model
	Title string
	Description string
	Participants []User `gorm:"many2many:user_chats;"`
}
