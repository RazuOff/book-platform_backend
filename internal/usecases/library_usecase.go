package usecases

import (
	"errors"
	"server/internal/domain/models"
	"server/internal/domain/repositories"

	"gorm.io/gorm"
)

type LibraryUseCase struct {
	libraryRepo repositories.LibraryRepository
}

func NewLibraryUseCase(libraryRepo repositories.LibraryRepository) *LibraryUseCase {
	return &LibraryUseCase{libraryRepo: libraryRepo}
}

type AddOrUpdateLibraryInput struct {
	UserID uint
	BookID uint
	Status string
}

func (uc *LibraryUseCase) AddOrUpdate(input AddOrUpdateLibraryInput) (*models.LibraryItem, error) {
	switch input.Status {
	case "to_read", "reading", "dropped", "finished", "favorite":
		// ok
	default:
		return nil, errors.New("invalid status")
	}

	item, err := uc.libraryRepo.FindByUserAndBook(input.UserID, input.BookID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			item = &models.LibraryItem{
				UserID: input.UserID,
				BookID: input.BookID,
				Status: input.Status,
			}
			if err := uc.libraryRepo.Create(item); err != nil {
				return nil, errors.New("failed to add")
			}
			return item, nil
		}
		return nil, errors.New("failed to upsert")
	}

	item.Status = input.Status
	if err := uc.libraryRepo.Update(item); err != nil {
		return nil, errors.New("failed to update")
	}

	return item, nil
}

func (uc *LibraryUseCase) GetItem(userID, bookID uint) (*models.LibraryItem, error) {
	item, err := uc.libraryRepo.FindByUserAndBook(userID, bookID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, errors.New("failed to get")
	}
	return item, nil
}

func (uc *LibraryUseCase) ListMyLibrary(userID uint, status string) ([]models.Book, error) {
	return uc.libraryRepo.FindByUserID(userID, status)
}

func (uc *LibraryUseCase) Remove(userID, bookID uint) error {
	return uc.libraryRepo.Delete(userID, bookID)
}
