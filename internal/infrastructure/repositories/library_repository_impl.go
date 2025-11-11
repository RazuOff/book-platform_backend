package repositories

import (
	"gorm.io/gorm"

	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/internal/infrastructure/database"
)

type libraryRepository struct {
	db *gorm.DB
}

func NewLibraryRepository() repositories.LibraryRepository {
	return &libraryRepository{db: database.GetDB()}
}

func (r *libraryRepository) Create(item *models.LibraryItem) error {
	return r.db.Create(item).Error
}

func (r *libraryRepository) FindByUserAndBook(userID, bookID uint) (*models.LibraryItem, error) {
	var item models.LibraryItem
	if err := r.db.Where("user_id = ? AND book_id = ?", userID, bookID).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *libraryRepository) FindByUserID(userID uint, status string) ([]models.Book, error) {
	var books []models.Book
	q := r.db.Table("books").Select("books.*").Joins("JOIN library_items li ON li.book_id = books.id").Where("li.user_id = ?", userID)
	switch status {
	case "to_read", "reading", "dropped", "finished", "favorite":
		q = q.Where("li.status = ?", status)
	}
	if err := q.Order("li.created_at DESC").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *libraryRepository) Update(item *models.LibraryItem) error {
	return r.db.Save(item).Error
}

func (r *libraryRepository) Delete(userID, bookID uint) error {
	return r.db.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&models.LibraryItem{}).Error
}

func (r *libraryRepository) CountByUserID(userID uint, status string) (int, error) {
	var count int64
	q := r.db.Model(&models.LibraryItem{}).Where("user_id = ?", userID)
	if status != "" {
		switch status {
		case "to_read", "reading", "dropped", "finished", "favorite":
			q = q.Where("status = ?", status)
		}
	}
	if err := q.Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
