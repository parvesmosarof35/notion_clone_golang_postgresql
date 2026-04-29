package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"time"

	"notion-app/database"
	"notion-app/models"
	"notion-app/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var input AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	tokenBytes := make([]byte, 16)
	rand.Read(tokenBytes)
	verToken := hex.EncodeToString(tokenBytes)

	var user models.User
	query := `INSERT INTO users (email, password, verification_token) VALUES ($1, $2, $3) RETURNING id`
	if err := database.DB.QueryRow(query, input.Email, string(hashed), verToken).Scan(&user.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
		return
	}

	verifyLink := "http://localhost:3000/verify?token=" + verToken
	go utils.SendEmail(input.Email, "Verify Your Notion Clone Account", "Click here to verify: "+verifyLink)

	// ** CRITICAL FOR LOCAL TESTING: Print the link directly to the console so you can verify even if email fails!
	log.Printf("\n\n🔥 [LOCAL DEV] Verification Link for %s: %s\n\n", input.Email, verifyLink)

	c.JSON(http.StatusCreated, gin.H{"message": "User registered. Please check your email to verify."})
}

func Login(c *gin.Context) {
	var input AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	query := `SELECT id, password, is_verified FROM users WHERE email = $1`
	err := database.DB.QueryRow(query, input.Email).Scan(&user.ID, &user.Password, &user.IsVerified)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if !user.IsVerified {
		c.JSON(http.StatusForbidden, gin.H{"error": "Please verify your email address first"})
		return
	}

	accToken, _ := utils.GenerateToken(user.ID, true)
	refToken, _ := utils.GenerateToken(user.ID, false)

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accToken,
		"refresh_token": refToken,
	})
}

func VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing token"})
		return
	}

	var userID int
	err := database.DB.QueryRow("UPDATE users SET is_verified = TRUE, verification_token = NULL WHERE verification_token = $1 RETURNING id", token).Scan(&userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired verification token."})
		return
	}

	accToken, _ := utils.GenerateToken(userID, true)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Email verified successfully!",
		"access_token": accToken,
	})
}

// ForgotPassword handles sending a reset email
func ForgotPassword(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokenBytes := make([]byte, 16)
	rand.Read(tokenBytes)
	resetToken := hex.EncodeToString(tokenBytes)
	expiry := time.Now().Add(1 * time.Hour)

	_, err := database.DB.Exec("UPDATE users SET reset_token = $1, reset_token_expiry = $2 WHERE email = $3", resetToken, expiry, input.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set reset token"})
		return
	}

	// Usually you'd send an actual reset link pointing to your React frontend, but we'll send the raw token here.
	go utils.SendEmail(input.Email, "Reset Your Password", "Click here to reset your password: http://localhost:3000/reset-password?token="+resetToken)

	c.JSON(http.StatusOK, gin.H{"message": "If that email exists, a reset link has been sent."})
}

// ResetPassword handles resetting the password
func ResetPassword(c *gin.Context) {
	var input struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 12)

	res, err := database.DB.Exec("UPDATE users SET password = $1, reset_token = NULL, reset_token_expiry = NULL WHERE reset_token = $2 AND reset_token_expiry > $3", string(hashed), input.Token, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset password"})
		return
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired reset token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password has been successfully reset. You can now log in!"})
}
