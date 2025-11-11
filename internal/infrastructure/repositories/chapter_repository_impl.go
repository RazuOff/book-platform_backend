package repositories

import (
	"database/sql"

	"gorm.io/gorm"

	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/internal/infrastructure/database"
)

type chapterRepository struct {
	db *gorm.DB
}

func NewChapterRepository() repositories.ChapterRepository {
	return &chapterRepository{db: database.GetDB()}
}

func (r *chapterRepository) Create(ch *models.Chapter) error {
	return r.db.Create(ch).Error
}

func (r *chapterRepository) FindByBookID(bookID uint) ([]models.Chapter, error) {
	var chapters []models.Chapter
	if err := r.db.Where("book_id = ?", bookID).Order("position ASC, created_at ASC").Find(&chapters).Error; err != nil {
		return nil, err
	}
	return chapters, nil
}

func (r *chapterRepository) FindByID(id uint) (*models.Chapter, error) {
	var ch models.Chapter
	if err := r.db.First(&ch, id).Error; err != nil {
		return nil, err
	}
	return &ch, nil
}

func (r *chapterRepository) Update(ch *models.Chapter) error {
	return r.db.Save(ch).Error
}

func (r *chapterRepository) Delete(id uint) error {
	return r.db.Delete(&models.Chapter{}, id).Error
}

func (r *chapterRepository) MaxPosition(bookID uint) (int, error) {
	var maxPos sql.NullInt64
	if err := r.db.Model(&models.Chapter{}).Where("book_id = ?", bookID).Select("MAX(position)").Scan(&maxPos).Error; err != nil {
		return 0, err
	}
	if maxPos.Valid {
		return int(maxPos.Int64), nil
	}
	return 0, nil
}
