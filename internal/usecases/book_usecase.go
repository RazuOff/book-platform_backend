package usecases

import (
	"errors"
	"server/internal/domain/models"
	"server/internal/domain/repositories"
)

type BookUseCase struct {
	bookRepo   repositories.BookRepository
	userRepo   repositories.UserRepository
	ratingRepo repositories.RatingRepository
}

func NewBookUseCase(bookRepo repositories.BookRepository, userRepo repositories.UserRepository, ratingRepo repositories.RatingRepository) *BookUseCase {
	return &BookUseCase{
		bookRepo:   bookRepo,
		userRepo:   userRepo,
		ratingRepo: ratingRepo,
	}
}

type CreateBookInput struct {
	UserID      uint
	Title       string
	Description string
	CoverURL    string
	FileURL     string
	Genre       string
	Visibility  string
	Content     string
}

func (uc *BookUseCase) CreateBook(input CreateBookInput) (*models.Book, error) {
	user, err := uc.userRepo.FindByID(input.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	book := &models.Book{
		UserID:      input.UserID,
		Title:       input.Title,
		Author:      user.Name,
		Description: input.Description,
		CoverURL:    input.CoverURL,
		FileURL:     input.FileURL,
		Genre:       input.Genre,
		Visibility:  input.Visibility,
		Content:     input.Content,
	}

	if err := uc.bookRepo.Create(book); err != nil {
		return nil, errors.New("failed to create book")
	}

	return book, nil
}

type UpdateBookInput struct {
	BookID      uint
	UserID      uint
	Title       string
	Description string
	CoverURL    string
	FileURL     string
	Genre       string
	Visibility  string
	Content     string
}

func (uc *BookUseCase) UpdateBook(input UpdateBookInput) (*models.Book, error) {
	book, err := uc.bookRepo.FindByID(input.BookID)
	if err != nil {
		return nil, errors.New("book not found")
	}

	if book.UserID != input.UserID {
		return nil, errors.New("forbidden")
	}

	book.Title = input.Title
	book.Description = input.Description
	book.CoverURL = input.CoverURL
	book.FileURL = input.FileURL
	book.Genre = input.Genre
	book.Visibility = input.Visibility
	book.Content = input.Content

	if err := uc.bookRepo.Update(book); err != nil {
		return nil, errors.New("failed to update book")
	}

	return book, nil
}

func (uc *BookUseCase) ListBooks(userID *uint) ([]models.Book, error) {
	if userID != nil {
		return uc.bookRepo.FindPublicOrByUser(*userID)
	}
	return uc.bookRepo.FindPublic()
}

func (uc *BookUseCase) GetBook(id uint, userID *uint) (*models.Book, error) {
	book, err := uc.bookRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	// Если книга приватная, проверяем что запрашивает автор
	if book.Visibility == "private" {
		if userID == nil || *userID != book.UserID {
			return nil, errors.New("book not found")
		}
	}
	return book, nil
}

func (uc *BookUseCase) ListMyBooks(userID uint) ([]models.Book, error) {
	return uc.bookRepo.FindByUserID(userID)
}

func (uc *BookUseCase) DeleteBook(bookID, userID uint) error {
	book, err := uc.bookRepo.FindByID(bookID)
	if err != nil {
		return errors.New("book not found")
	}

	if book.UserID != userID {
		return errors.New("forbidden")
	}

	return uc.bookRepo.Delete(bookID)
}

func (uc *BookUseCase) GetPopularBooks(limit int, days int) ([]models.Book, error) {
	// Получаем ID книг с наибольшим количеством оценок за последние N дней
	bookIDs, err := uc.ratingRepo.FindPopularBookIDs(limit, days)
	if err != nil {
		return nil, errors.New("failed to find popular books")
	}

	if len(bookIDs) == 0 {
		return []models.Book{}, nil
	}

	// Получаем книги по ID
	books, err := uc.bookRepo.FindByIDs(bookIDs)
	if err != nil {
		return nil, errors.New("failed to fetch books")
	}

	// Создаем map для быстрого поиска книг по ID
	bookMap := make(map[uint]models.Book)
	for _, book := range books {
		if book.Visibility == "public" {
			bookMap[book.ID] = book
		}
	}

	// Сохраняем порядок по bookIDs и фильтруем только публичные
	var publicBooks []models.Book
	for _, id := range bookIDs {
		if book, exists := bookMap[id]; exists {
			publicBooks = append(publicBooks, book)
		}
	}

	return publicBooks, nil
}

func (uc *BookUseCase) GetNewBooks(days int) ([]models.Book, error) {
	return uc.bookRepo.FindPublicRecent(days)
}
