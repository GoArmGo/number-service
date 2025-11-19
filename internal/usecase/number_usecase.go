package usecase

import "context"

type NumberUsecase interface {
	AddNumber(ctx context.Context, value int) ([]int, error)
	GetNumbers(ctx context.Context) ([]int, error)
}
