package usecases

import (
	"server/internal/domain/repositories"
)

type StatsUseCase struct {
	bookRepo    repositories.BookRepository
	ratingRepo  repositories.RatingRepository
	libraryRepo repositories.LibraryRepository
}

func NewStatsUseCase(bookRepo repositories.BookRepository, ratingRepo repositories.RatingRepository, libraryRepo repositories.LibraryRepository) *StatsUseCase {
	return &StatsUseCase{
		bookRepo:    bookRepo,
		ratingRepo:  ratingRepo,
		libraryRepo: libraryRepo,
	}
}

type UserStats struct {
	PublishedBooks  int `json:"publishedBooks"`
	ReadBooks       int `json:"readBooks"`
	ReceivedRatings int `json:"receivedRatings"`
}

func (uc *StatsUseCase) GetUserStats(userID uint) (*UserStats, error) {
	// Получаем все книги пользователя
	books, err := uc.bookRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	publishedBooks := len(books)

	// Количество прочитанных книг (finished в библиотеке)
	readBooks, err := uc.libraryRepo.CountByUserID(userID, "finished")
	if err != nil {
		return nil, err
	}

	// Получаем ID всех книг пользователя
	bookIDs := make([]uint, len(books))
	for i, book := range books {
		bookIDs[i] = book.ID
	}

	// Количество полученных оценок
	receivedRatings, err := uc.ratingRepo.CountByBookIDs(bookIDs)
	if err != nil {
		return nil, err
	}

	return &UserStats{
		PublishedBooks:  publishedBooks,
		ReadBooks:       readBooks,
		ReceivedRatings: receivedRatings,
	}, nil
}
