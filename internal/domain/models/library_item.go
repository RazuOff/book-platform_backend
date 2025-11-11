package models

import "time"

type LibraryItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"userId"`
	BookID    uint      `json:"bookId"`
	Status    string    `json:"status"` // to_read | reading | dropped | finished | favorite
	CreatedAt time.Time `json:"createdAt"`
}
