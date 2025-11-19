package service

import (
	"context"

	"github.com/GoArmGo/number-service/internal/repository"
	"github.com/GoArmGo/number-service/internal/usecase"
	"log/slog"
)

type NumberService struct {
	repo   repository.NumberRepository
	logger *slog.Logger
}

func NewNumberService(repo repository.NumberRepository, logger *slog.Logger) usecase.NumberUsecase {
	return &NumberService{
		repo:   repo,
		logger: logger,
	}
}

func (s *NumberService) AddNumber(ctx context.Context, value int) ([]int, error) {
	s.logger.Info("service: AddNumber called", "value", value)
	list, err := s.repo.InsertAndGetAllSorted(ctx, value)
	if err != nil {
		s.logger.Error("service: InsertAndGetAllSorted failed", "err", err)
		return nil, err
	}
	return list, nil
}

func (s *NumberService) GetNumbers(ctx context.Context) ([]int, error) {
	s.logger.Info("service: GetNumbers called")
	list, err := s.repo.GetAllSorted(ctx)
	if err != nil {
		s.logger.Error("service: GetAllSorted failed", "err", err)
		return nil, err
	}
	return list, nil
}
