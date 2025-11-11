package repositories

import (
	"time"

	"gorm.io/gorm"

	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/internal/infrastructure/database"
)

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository() repositories.BookRepository {
	return &bookRepository{db: database.GetDB()}
}

func (r *bookRepository) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepository) FindByID(id uint) (*models.Book, error) {
	var book models.Book
	if err := r.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepository) FindByIDs(ids []uint) ([]models.Book, error) {
	if len(ids) == 0 {
		return []models.Book{}, nil
	}
	var books []models.Book
	if err := r.db.Where("id IN ?", ids).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) FindAll() ([]models.Book, error) {
	var books []models.Book
	if err := r.db.Order("created_at DESC").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) FindPublic() ([]models.Book, error) {
	var books []models.Book
	if err := r.db.Where("visibility = ?", "public").Order("created_at DESC").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) FindPublicRecent(days int) ([]models.Book, error) {
	var books []models.Book
	sinceDate := time.Now().AddDate(0, 0, -days)
	if err := r.db.Where("visibility = ? AND created_at >= ?", "public", sinceDate).
		Order("created_at DESC").
		Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) FindPublicOrByUser(userID uint) ([]models.Book, error) {
	var books []models.Book
	if err := r.db.Where("visibility = ? OR user_id = ?", "public", userID).Order("created_at DESC").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) FindByUserID(userID uint) ([]models.Book, error) {
	var books []models.Book
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepository) Update(book *models.Book) error {
	return r.db.Save(book).Error
}

func (r *bookRepository) Delete(id uint) error {
	return r.db.Delete(&models.Book{}, id).Error
}
