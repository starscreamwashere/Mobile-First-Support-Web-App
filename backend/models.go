package main

import (
	"time"
)

type User struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	Name     string    `json:"name"`
	Email    string    `gorm:"unique;not null" json:"email"`
	Password string    `json:"password"` // We will hash this
	CreatedAt time.Time `json:"created_at"`
}

type Ticket struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"user_id"` // Links to User.ID
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Status    string    `json:"status"` // open, pending, closed
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"user_id"`
	Sender    string    `json:"sender"` // "user" or "bot"
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}