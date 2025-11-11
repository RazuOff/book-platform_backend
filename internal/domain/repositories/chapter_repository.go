package repositories

import "server/internal/domain/models"

type ChapterRepository interface {
	Create(ch *models.Chapter) error
	FindByBookID(bookID uint) ([]models.Chapter, error)
	FindByID(id uint) (*models.Chapter, error)
	Update(ch *models.Chapter) error
	Delete(id uint) error
	MaxPosition(bookID uint) (int, error)
}
