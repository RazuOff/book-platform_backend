package repositories

import (
	"gorm.io/gorm"

	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/internal/infrastructure/database"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository() repositories.UserRepository {
	return &userRepository{db: database.GetDB()}
}

func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}
