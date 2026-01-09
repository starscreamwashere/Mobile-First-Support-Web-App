package main

import (
	"fmt"
	"os" // Required to read environment variables

	"github.com/joho/godotenv" // Required to load .env file
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// 1. Load the .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file, using system env")
	}

	// 2. Get values from environment
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// 3. Construct the DSN string dynamically
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", 
		host, user, password, dbname, port)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Failed to connect to database! Check your .env file.")
	}

	database.AutoMigrate(&User{}, &Ticket{}, &Message{})

	DB = database
	fmt.Println("Database Connected Successfully via Environment Variables")
}