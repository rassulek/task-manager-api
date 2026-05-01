package models

import "time"

type Task struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	Title    string    `json:"title"`
	Status   string    `json:"status"`
	Deadline time.Time `json:"deadline"`
	BoardID  uint      `json:"board_id"`
}
