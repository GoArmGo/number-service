package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type mockDBRepo struct{}

func (m *mockDBRepo) InsertAndGetAllSorted(ctx context.Context, value int) ([]int, error) {
	return []int{1, 2, 3}, nil
}

func (m *mockDBRepo) GetAllSorted(ctx context.Context) ([]int, error) {
	return []int{1, 2, 3}, nil
}

func TestNumberRepository(t *testing.T) {

	repo := &mockDBRepo{}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	got, err := repo.InsertAndGetAllSorted(ctx, 3)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, got)

	got2, err := repo.GetAllSorted(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, got2)
}
