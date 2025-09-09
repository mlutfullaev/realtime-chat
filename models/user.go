package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FirstName string
	LastName string
	Username string `gorm:"unique"`
	Chats []Chat `gorm:"many2many:user_chats;"`
}
