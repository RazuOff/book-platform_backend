package repositories

import "server/internal/domain/models"

type BookRepository interface {
	Create(book *models.Book) error
	FindByID(id uint) (*models.Book, error)
	FindByIDs(ids []uint) ([]models.Book, error)
	FindAll() ([]models.Book, error)
	FindPublic() ([]models.Book, error)
	FindPublicRecent(days int) ([]models.Book, error) // public books created in last N days
	FindPublicOrByUser(userID uint) ([]models.Book, error)
	FindByUserID(userID uint) ([]models.Book, error)
	Update(book *models.Book) error
	Delete(id uint) error
}
