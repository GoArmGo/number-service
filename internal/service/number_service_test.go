package service

import (
	"context"
	"io"
	"testing"

	"log/slog"

	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	numbers []int
}

func (m *mockRepo) SaveNumber(ctx context.Context, value int) error {
	m.numbers = append(m.numbers, value)
	return nil
}

func (m *mockRepo) GetAllSorted(ctx context.Context) ([]int, error) {
	return m.numbers, nil
}

func (m *mockRepo) InsertAndGetAllSorted(ctx context.Context, value int) ([]int, error) {
	m.numbers = append(m.numbers, value)
	return m.numbers, nil
}

func TestNumberService(t *testing.T) {

	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))

	mock := &mockRepo{numbers: []int{}}

	s := NewNumberService(mock, log)

	ctx := context.Background()

	got, err := s.AddNumber(ctx, 3)
	assert.NoError(t, err)
	assert.Equal(t, []int{3}, got)

	got, err = s.AddNumber(ctx, 7)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 7}, got)

	got, err = s.GetNumbers(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 7}, got)
}
