package usecase

import (
	"context"
	"example/gitlab-notifications/internal/entity"
	"math/rand"
)

type UserUseCase struct {
	repo UserRepo
	cfg  Config
}

type UserRepo interface {
	CreateUserToken(context.Context, string, string) error
	AddUser(context.Context, string, int64) error
	GetChatById(context.Context, string) (*entity.User, error)
	GetAllUsers(context.Context) (*[]entity.User, error)
	GetUser(context.Context, string) (*entity.User, error)
	DeleteUser(context.Context, string) error
}

type Config interface {
	GetTokenLength() int
	GetTokenAttempts() int
}

func NewUser(c Config, r UserRepo) *UserUseCase {
	return &UserUseCase{
		repo: r,
		cfg:  c,
	}
}

func (u UserUseCase) GenerateNewUser(ctx context.Context, desctiption string) (string, error) {
	token := generateRandomString(u.cfg.GetTokenLength())

	users, err := u.repo.GetAllUsers(ctx)
	if err != nil {
		return "", err
	}

	isUnique := true
	for i := 0; i < u.cfg.GetTokenAttempts(); i++ {
		for _, u := range *users {
			if u.Token == token {
				isUnique = false
				break
			}
		}
		if isUnique {
			break
		} else {
			token = generateRandomString(u.cfg.GetTokenLength())
		}
	}

	if err := u.repo.CreateUserToken(ctx, token, desctiption); err != nil {
		return "", err
	}
	return token, nil
}

const letterRunes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateRandomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func (u UserUseCase) RegisterUser(ctx context.Context, token string, chatId int64) {
	u.repo.AddUser(ctx, token, chatId)
}

func (u UserUseCase) RemoveUser(ctx context.Context, token string) (*entity.User, error) {
	u.repo.GetUser(ctx, token)
	err := u.repo.DeleteUser(ctx, token)
	return nil, err
}

func (u *UserUseCase) GetUsers(ctx context.Context) (*[]entity.User, error) {
	return u.repo.GetAllUsers(ctx)
}
