package usecases

import (
	"errors"
	"server/internal/domain/models"
	"server/internal/domain/repositories"
)

type RatingUseCase struct {
	ratingRepo repositories.RatingRepository
}

func NewRatingUseCase(ratingRepo repositories.RatingRepository) *RatingUseCase {
	return &RatingUseCase{ratingRepo: ratingRepo}
}

type SetRatingInput struct {
	UserID uint
	BookID uint
	Score  int
}

func (uc *RatingUseCase) SetRating(input SetRatingInput) (*models.Rating, error) {
	if input.Score < 1 || input.Score > 10 {
		return nil, errors.New("score must be between 1 and 10")
	}

	existing, err := uc.ratingRepo.FindByUserAndBook(input.UserID, input.BookID)
	if err != nil {
		// Create new
		rating := &models.Rating{
			UserID: input.UserID,
			BookID: input.BookID,
			Score:  input.Score,
		}
		if err := uc.ratingRepo.Create(rating); err != nil {
			return nil, errors.New("failed to create rating")
		}
		return rating, nil
	}

	// Update existing
	existing.Score = input.Score
	if err := uc.ratingRepo.Update(existing); err != nil {
		return nil, errors.New("failed to update rating")
	}
	return existing, nil
}

func (uc *RatingUseCase) GetUserRating(userID, bookID uint) (*models.Rating, error) {
	rating, err := uc.ratingRepo.FindByUserAndBook(userID, bookID)
	if err != nil {
		return nil, nil // No rating yet
	}
	return rating, nil
}

func (uc *RatingUseCase) GetAverageScore(bookID uint) (float64, int, error) {
	return uc.ratingRepo.AverageScore(bookID)
}
