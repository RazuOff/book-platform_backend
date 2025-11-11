package repositories

import "server/internal/domain/models"

type RatingRepository interface {
	Create(rating *models.Rating) error
	FindByUserAndBook(userID, bookID uint) (*models.Rating, error)
	FindByBookID(bookID uint) ([]models.Rating, error)
	Update(rating *models.Rating) error
	AverageScore(bookID uint) (float64, int, error)         // average, count
	FindPopularBookIDs(limit int, days int) ([]uint, error) // book IDs with most ratings in last N days
	CountByBookIDs(bookIDs []uint) (int, error)             // count ratings for books
}
