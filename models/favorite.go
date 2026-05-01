package models

import "time"

type Favorite struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	UserID    uint `json:"user_id"`
	TaskID    uint `json:"task_id"`
	CreatedAt time.Time
}
