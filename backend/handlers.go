package main

import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// --- AUTH HANDLERS ---

func Signup(c *gin.Context) {
	var input User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	input.Password = string(hashedPassword)
	input.CreatedAt = time.Now()

	if err := DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User created", "user_id": input.ID})
}

func Login(c *gin.Context) {
	var input User
	var user User
	c.ShouldBindJSON(&input)

	if err := DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// --- TICKET HANDLERS ---

func CreateTicket(c *gin.Context) {
	var ticket Ticket
	c.ShouldBindJSON(&ticket)
	ticket.CreatedAt = time.Now()
	ticket.Status = "open"
	DB.Create(&ticket)
	c.JSON(http.StatusOK, ticket)
}

func GetTickets(c *gin.Context) {
	var tickets []Ticket
	DB.Find(&tickets)
	c.JSON(http.StatusOK, tickets)
}

// --- CHAT HANDLERS ---

func SaveMessage(c *gin.Context) {
	var msg Message
	c.ShouldBindJSON(&msg)
	msg.CreatedAt = time.Now()
	DB.Create(&msg)
	c.JSON(http.StatusOK, msg)
}

func GetMessages(c *gin.Context) {
	userID := c.Param("user_id")
	var messages []Message
	DB.Where("user_id = ?", userID).Find(&messages)
	c.JSON(http.StatusOK, messages)
}

// --- ADMIN HANDLERS ---

func GetUsers(c *gin.Context) {
	var users []User
	DB.Find(&users)
	c.JSON(http.StatusOK, users)
}

// handlers.go

func UpdateTicketStatus(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Status string `json:"status"`
	}
	
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	DB.Model(&Ticket{}).Where("id = ?", id).Update("status", input.Status)
	c.JSON(200, gin.H{"message": "Status updated"})
}