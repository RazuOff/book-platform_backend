package models

import "time"

type Chapter struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookID    uint      `json:"bookId"`
	Title     string    `json:"title"`
	Position  int       `json:"position"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
