package controllers

import (
	"context"
	"event-app/config"
	"event-app/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imagekit-developer/imagekit-go/v2"
	"github.com/imagekit-developer/imagekit-go/v2/option"
)

func initImageKit() *imagekit.Client {
	client := imagekit.NewClient(
		option.WithPrivateKey(os.Getenv("IMAGE_KIT_PRIVATE_KEY")),
	)

	return &client
}

// Function Handlers
func CreateEvent(c *gin.Context) {
	userId, _ := c.Get("userId")

	// Accept form data file
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Could not read image file",
		})
		return
	}
	defer file.Close()

	// 1. Upload image to ImageKit
	fileName := header.Filename
	ik := initImageKit()
	uploadRes, errUpload := ik.Files.Upload(context.Background(), imagekit.FileUploadParams{
		File: 	 file,
		FileName: fileName,
	})

	if errUpload != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not upload image to ImageKit",
			"error": errUpload.Error(),
		})
		return
	}

	parsedTime, _ := time.Parse(time.RFC3339, c.PostForm("datetime"))

	// 2. Save event data to database
	event := models.Event{
		Name: c.PostForm("name"),
		Description: c.PostForm("description"),
		Location: c.PostForm("location"),
		Datetime: parsedTime,
		Image: uploadRes.URL,
		ImageId: uploadRes.FileID,
		UserId: userId.(int),
	}

	config.DB.Create(&event)
	c.JSON(http.StatusCreated,
		gin.H{
			"message": "Event Created",
			"event": event,
		})
}

func GetEvents(context *gin.Context) {
	var events []models.Event
	
	config.DB.Find(&events)
	context.JSON(http.StatusOK, gin.H{
		"message": "Events Retrieved",
		"events": events,
	})
}

func GetEventById(context *gin.Context) {
	var event models.Event
	paramsId := context.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error;
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "Event not found",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Event Retrieved",
		"event": event,
	})
}

func UpdateEvent(c *gin.Context) {
	userId, _ := c.Get("userId")

	var event models.Event
	paramsId := c.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error;
	if eventData != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Event not found",
		})
		return
	}

	if event.UserId != userId.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to update this event",
		})
		return
	}

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()

		ik := initImageKit()

		// Upload new image to ImageKit
		fileName := header.Filename

		uploadRes, errUpload := ik.Files.Upload(context.Background(), imagekit.FileUploadParams{
		File: 	 file,
		FileName: fileName,
	})

	if errUpload == nil {
		// Delete old image from ImageKit
		if event.ImageId != "" {
			ik.Files.Delete(context.Background(), event.ImageId)
		}

		// Upload new image and update event
		event.Image = uploadRes.URL
		event.ImageId = uploadRes.FileID
	}
	}

	if name := c.PostForm("name"); name != "" {
		event.Name = name
	}
	if description := c.PostForm("description"); description != "" {
		event.Description = description
	}
	if location := c.PostForm("location"); location != "" {
		event.Location = location
	}
	if datetime := c.PostForm("datetime"); datetime != "" {
		parsedTime, errParse := time.Parse(time.RFC3339, datetime)
		if errParse == nil {
			event.Datetime = parsedTime
		}
	}
	
	config.DB.Save(&event)
	c.JSON(http.StatusOK, gin.H{
		"message": "Event Updated",
		"event": event,
	})
}

func DeleteEvent(c *gin.Context) {
	userId, _ := c.Get("userId")

	var event models.Event
	paramsId := c.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error;
	if eventData != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Event not found",
		})
		return
	}

	if event.UserId != userId.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to delete this event",
		})
		return
	}

	if event.ImageId != "" {
		ik := initImageKit()
		ik.Files.Delete(context.Background(), event.ImageId)
	}

	config.DB.Unscoped().Delete(&event)
	c.JSON(http.StatusOK, gin.H{
		"message": "Event Deleted",
	})
}