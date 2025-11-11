package repositories

import "server/internal/domain/models"

type LibraryRepository interface {
	Create(item *models.LibraryItem) error
	FindByUserAndBook(userID, bookID uint) (*models.LibraryItem, error)
	FindByUserID(userID uint, status string) ([]models.Book, error)
	CountByUserID(userID uint, status string) (int, error) // count books by status
	Update(item *models.LibraryItem) error
	Delete(userID, bookID uint) error
}
