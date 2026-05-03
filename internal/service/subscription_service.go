package service

import (
	"errors"

	"github.com/yourusername/news-aggregator/internal/models"
	"github.com/yourusername/news-aggregator/internal/repository"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Subscribe(userID uint, category string) (*models.Subscription, error) {
	if category == "" {
		return nil, errors.New("категория не может быть пустой")
	}

	sub := &models.Subscription{
		UserID:   userID,
		Category: category,
	}

	err := s.repo.Create(sub)
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *SubscriptionService) Unsubscribe(id uint) error {
	return s.repo.Delete(id)
}

func (s *SubscriptionService) GetUserSubscriptions(userID uint) ([]models.Subscription, error) {
	return s.repo.GetByUserID(userID)
}
