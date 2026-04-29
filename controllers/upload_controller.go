package controllers

import (
	"context"
	"net/http"
	"notion-app/config"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/gin-gonic/gin"
)

// UploadImage handles image uploads directly to Cloudinary
func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to upload image from form"})
		return
	}

	// Read file
	fileReader, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open uploaded file"})
		return
	}
	defer fileReader.Close()

	// Initialize Cloudinary
	cld, err := cloudinary.NewFromParams(
		config.GetEnv("CLOUDINARY_CLOUD_NAME", ""),
		config.GetEnv("CLOUDINARY_API_KEY", ""),
		config.GetEnv("CLOUDINARY_API_SECRET", ""),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cloudinary configuration failed"})
		return
	}

	// Upload to Cloudinary
	ctx := context.Background()
	resp, err := cld.Upload.Upload(ctx, fileReader, uploader.UploadParams{Folder: "notion-clone"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload to Cloudinary"})
		return
	}

	// Success
	c.JSON(http.StatusOK, gin.H{
		"message": "Upload successful",
		"url":     resp.SecureURL, // Returns the HTTPS URL from Cloudinary
	})
}
