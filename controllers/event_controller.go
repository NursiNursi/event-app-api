package controllers

import (
	"event-app/config"
	"event-app/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Function Handlers
func CreateEvent(context *gin.Context) {
	userId, _ := context.Get("userId")

	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error": err.Error(),
		})

		return
	}

	event.UserId = userId.(int)

	config.DB.Create(&event)
	context.JSON(http.StatusCreated,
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

func UpdateEvent(context *gin.Context) {
	userId, _ := context.Get("userId")

	var event models.Event
	paramsId := context.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error;
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "Event not found",
		})
		return
	}

	if event.UserId != userId.(int) {
		context.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to update this event",
		})
		return
	}

	var input models.Event
	err := context.ShouldBindJSON(&input)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error": err.Error(),
		})

		return
	}

	config.DB.Model(&event).Updates(input)
	context.JSON(http.StatusOK, gin.H{
		"message": "Event Updated",
		"event": event,
	})
}

func DeleteEvent(context *gin.Context) {
	userId, _ := context.Get("userId")

	var event models.Event
	paramsId := context.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error;
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "Event not found",
		})
		return
	}

	if event.UserId != userId.(int) {
		context.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to delete this event",
		})
		return
	}

	config.DB.Unscoped().Delete(&event)
	context.JSON(http.StatusOK, gin.H{
		"message": "Event Deleted",
	})
}