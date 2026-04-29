package controllers

import (
	"database/sql"
	"net/http"
	"notion-app/database"
	"notion-app/models"

	"github.com/gin-gonic/gin"
)

// GetNotes fetches all notes
func GetNotes(c *gin.Context) {
	userID, _ := c.Get("user_id")

	rows, err := database.DB.Query("SELECT id, title, content, cover_image, parent_id, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY updated_at DESC", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var notes []models.Note
	for rows.Next() {
		var n models.Note
		var coverImage sql.NullString
		var content sql.NullString
		var parentID sql.NullInt64
		
		if err := rows.Scan(&n.ID, &n.Title, &content, &coverImage, &parentID, &n.CreatedAt, &n.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database parsing error: " + err.Error()})
			return
		}
		
		if coverImage.Valid {
			n.CoverImage = coverImage.String
		}
		if content.Valid {
			n.Content = content.String
		} else {
			n.Content = ""
		}
		if parentID.Valid {
			pid := int(parentID.Int64)
			n.ParentID = &pid
		}
		notes = append(notes, n)
	}
	
	if notes == nil {
		notes = []models.Note{}
	}
	
	c.JSON(http.StatusOK, notes)
}

// CreateNote creates a new note
func CreateNote(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var n models.Note
	if err := c.ShouldBindJSON(&n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if n.Title == "" {
		n.Title = "Untitled"
	}

	query := `INSERT INTO notes (title, content, cover_image, parent_id, user_id) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`
	
	var coverImage interface{}
	if n.CoverImage == "" {
		coverImage = nil
	} else {
		coverImage = n.CoverImage
	}

	err := database.DB.QueryRow(query, n.Title, n.Content, coverImage, n.ParentID, userID).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, n)
}

// UpdateNote updates a note
func UpdateNote(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var n models.Note
	if err := c.ShouldBindJSON(&n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	query := `UPDATE notes SET title = $1, content = $2, cover_image = $3, parent_id = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $5 AND user_id = $6 RETURNING updated_at`
	
	var coverImage interface{}
	if n.CoverImage == "" {
		coverImage = nil
	} else {
		coverImage = n.CoverImage
	}

	err := database.DB.QueryRow(query, n.Title, n.Content, coverImage, n.ParentID, id, userID).Scan(&n.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update note or unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Note updated", "updated_at": n.UpdatedAt})
}

// DeleteNote deletes a note
func DeleteNote(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	res, err := database.DB.Exec("DELETE FROM notes WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
		return
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Note not found or unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Note deleted"})
}
