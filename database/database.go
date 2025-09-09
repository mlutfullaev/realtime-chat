package database

import (
	"fmt"
	"log"
	"sync"
	"telegram/config"
	"telegram/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	dbInstance *gorm.DB
	once sync.Once
)

func InitDB() {
	once.Do(func () {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		 	config.Config("POSTGRES_HOST"), config.Config("POSTGRES_USER"),
			config.Config("POSTGRES_PASSWORD"),
			config.Config("POSTGRES_DATABASE_NAME"),
			config.Config("POSTGRES_PORT"),
		)

		DB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

		if err != nil {
			log.Fatal(err)
		}

		err = DB.AutoMigrate(&models.Message{}, &models.Chat{}, &models.User{})
		if err != nil {
			log.Fatal(err)
		}

		dbInstance = DB

		log.Println("Database connection initialized")
	})
}
