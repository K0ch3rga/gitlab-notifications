package usecase

import (
	"context"
	"fmt"

	"example/gitlab-notifications/internal/entity"
)

type SuscribtionUseCase struct {
	repo  SubscribtionRepo
	urepo UserRepo
	cfg   Config
}

type SubscribtionRepo interface {
	AddSubscription(context.Context, string, string) error
	DeleteSubscription(context.Context, string) error
	GetAllSubscribtionsByUser(context.Context, string) (*[]entity.Subscribtion, error)
	GetUserProjectSubscribtion(context.Context, string, string) (*[]entity.Subscribtion, error)
	GetSubscribtionById(context.Context, string) (*entity.Subscribtion, error)
}

func NewSubscribtion(c Config, r SubscribtionRepo, ur UserRepo) *SuscribtionUseCase {
	return &SuscribtionUseCase{
		repo:  r,
		urepo: ur,
		cfg:   c,
	}
}

func (u SuscribtionUseCase) Subscribe(ctx context.Context, userId string, projectID string, subType string) error {
	sub, err := u.repo.GetUserProjectSubscribtion(ctx, userId, projectID)
	if err != nil {
		return err
	}
	if sub != nil {
		return fmt.Errorf("user %s already subscribed on event %s at project %s", userId, subType, projectID)
	}
	err = u.repo.AddSubscription(ctx, userId, projectID)
	return err
}

func (u SuscribtionUseCase) Unsubscribe(ctx context.Context, subId string) (*entity.Subscribtion, error) {
	subscribtion, err := u.repo.GetSubscribtionById(ctx, subId)
	if err != nil {
		return nil, err
	}
	err = u.repo.DeleteSubscription(ctx, subId)
	if err != nil {
		return nil, err
	}
	return subscribtion, nil
}

func (u SuscribtionUseCase) GetUserSubscribtions(ctx context.Context, userId string) (*[]entity.Subscribtion, error) {
	u.repo.GetAllSubscribtionsByUser(ctx, userId)
	return nil, nil
}
