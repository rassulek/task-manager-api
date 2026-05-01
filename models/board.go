package models

type Board struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Name   string `json:"name"`
	UserID uint   `json:"user_id"`
}
