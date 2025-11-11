package repositories

import (
	"time"

	"gorm.io/gorm"

	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/internal/infrastructure/database"
)

type ratingRepository struct {
	db *gorm.DB
}

func NewRatingRepository() repositories.RatingRepository {
	return &ratingRepository{db: database.GetDB()}
}

func (r *ratingRepository) Create(rating *models.Rating) error {
	return r.db.Create(rating).Error
}

func (r *ratingRepository) FindByUserAndBook(userID, bookID uint) (*models.Rating, error) {
	var rating models.Rating
	if err := r.db.Where("user_id = ? AND book_id = ?", userID, bookID).First(&rating).Error; err != nil {
		return nil, err
	}
	return &rating, nil
}

func (r *ratingRepository) FindByBookID(bookID uint) ([]models.Rating, error) {
	var ratings []models.Rating
	if err := r.db.Where("book_id = ?", bookID).Find(&ratings).Error; err != nil {
		return nil, err
	}
	return ratings, nil
}

func (r *ratingRepository) Update(rating *models.Rating) error {
	return r.db.Save(rating).Error
}

func (r *ratingRepository) AverageScore(bookID uint) (float64, int, error) {
	var result struct {
		Avg   float64
		Count int
	}
	if err := r.db.Model(&models.Rating{}).
		Select("COALESCE(AVG(score), 0) as avg, COUNT(*) as count").
		Where("book_id = ?", bookID).
		Scan(&result).Error; err != nil {
		return 0, 0, err
	}
	return result.Avg, result.Count, nil
}

func (r *ratingRepository) FindPopularBookIDs(limit int, days int) ([]uint, error) {
	var bookIDs []uint
	sinceDate := time.Now().AddDate(0, 0, -days)

	if err := r.db.Model(&models.Rating{}).
		Select("book_id").
		Where("created_at >= ?", sinceDate).
		Group("book_id").
		Order("COUNT(*) DESC").
		Limit(limit).
		Pluck("book_id", &bookIDs).Error; err != nil {
		return nil, err
	}

	return bookIDs, nil
}

func (r *ratingRepository) CountByBookIDs(bookIDs []uint) (int, error) {
	if len(bookIDs) == 0 {
		return 0, nil
	}
	var count int64
	if err := r.db.Model(&models.Rating{}).
		Where("book_id IN ?", bookIDs).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
