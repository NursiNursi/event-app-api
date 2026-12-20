package models

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	gorm.Model
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	Image 		 string    `json:"image"`
	ImageId		 string    `json:"imageId"`
	UserId      int      `json:"userId"`
	User        User      `json:"-" gorm:"foreignKey:UserId"`
	Datetime    time.Time `json:"datetime" binding:"required"`
}