package usecases

import (
	"errors"
	"server/internal/domain/models"
	"server/internal/domain/repositories"
	"server/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	userRepo repositories.UserRepository
}

func NewAuthUseCase(userRepo repositories.UserRepository) *AuthUseCase {
	return &AuthUseCase{userRepo: userRepo}
}

type RegisterInput struct {
	Email    string
	Password string
	Name     string
}

type RegisterOutput struct {
	Token string
	User  *models.User
}

func (uc *AuthUseCase) Register(input RegisterInput) (*RegisterOutput, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	user := &models.User{
		Email:    input.Email,
		Password: string(hashed),
		Name:     input.Name,
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, errors.New("email already in use")
	}

	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &RegisterOutput{Token: token, User: user}, nil
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	Token string
	User  *models.User
}

func (uc *AuthUseCase) Login(input LoginInput) (*LoginOutput, error) {
	user, err := uc.userRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &LoginOutput{Token: token, User: user}, nil
}
