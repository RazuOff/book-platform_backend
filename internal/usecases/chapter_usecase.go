package usecases

import (
	"errors"
	"server/internal/domain/models"
	"server/internal/domain/repositories"
)

type ChapterUseCase struct {
	chapterRepo repositories.ChapterRepository
	bookRepo    repositories.BookRepository
}

func NewChapterUseCase(chRepo repositories.ChapterRepository, bookRepo repositories.BookRepository) *ChapterUseCase {
	return &ChapterUseCase{chapterRepo: chRepo, bookRepo: bookRepo}
}

func (uc *ChapterUseCase) List(bookID uint) ([]models.Chapter, error) {
	return uc.chapterRepo.FindByBookID(bookID)
}

func (uc *ChapterUseCase) Get(chapterID uint) (*models.Chapter, error) {
	ch, err := uc.chapterRepo.FindByID(chapterID)
	if err != nil {
		return nil, errors.New("chapter not found")
	}
	return ch, nil
}

type CreateChapterInput struct {
	BookID  uint
	UserID  uint
	Title   string
	Content string
}

func (uc *ChapterUseCase) Create(input CreateChapterInput) (*models.Chapter, error) {
	book, err := uc.bookRepo.FindByID(input.BookID)
	if err != nil {
		return nil, errors.New("book not found")
	}
	if book.UserID != input.UserID {
		return nil, errors.New("forbidden")
	}
	maxPos, err := uc.chapterRepo.MaxPosition(input.BookID)
	if err != nil {
		return nil, err
	}
	ch := &models.Chapter{BookID: input.BookID, Title: input.Title, Content: input.Content, Position: maxPos + 1}
	if err := uc.chapterRepo.Create(ch); err != nil {
		return nil, errors.New("failed to create chapter")
	}
	return ch, nil
}

type UpdateChapterInput struct {
	ChapterID uint
	UserID    uint
	Title     string
	Content   string
}

func (uc *ChapterUseCase) Update(input UpdateChapterInput) (*models.Chapter, error) {
	ch, err := uc.chapterRepo.FindByID(input.ChapterID)
	if err != nil {
		return nil, errors.New("chapter not found")
	}
	book, err := uc.bookRepo.FindByID(ch.BookID)
	if err != nil || book.UserID != input.UserID {
		return nil, errors.New("forbidden")
	}
	ch.Title = input.Title
	ch.Content = input.Content
	if err := uc.chapterRepo.Update(ch); err != nil {
		return nil, errors.New("failed to update chapter")
	}
	return ch, nil
}

func (uc *ChapterUseCase) Delete(chapterID uint, userID uint) error {
	ch, err := uc.chapterRepo.FindByID(chapterID)
	if err != nil {
		return errors.New("chapter not found")
	}
	book, err := uc.bookRepo.FindByID(ch.BookID)
	if err != nil || book.UserID != userID {
		return errors.New("forbidden")
	}
	return uc.chapterRepo.Delete(chapterID)
}
