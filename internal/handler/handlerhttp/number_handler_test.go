package handlerhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"log/slog"

	"github.com/stretchr/testify/assert"
)

type mockUsecase struct{}

func (m *mockUsecase) AddNumber(ctx context.Context, value int) ([]int, error) {
	return []int{1, 2, 3}, nil
}

func (m *mockUsecase) GetNumbers(ctx context.Context) ([]int, error) {
	return []int{1, 2, 3}, nil
}

func TestNumberHandler_CreateNumber(t *testing.T) {
	log := slog.New(slog.NewTextHandler(nil, nil))

	u := &mockUsecase{}
	h := NewNumberHandler(u, log)

	reqBody := []byte(`{"value":3}`)
	req := httptest.NewRequest(http.MethodPost, "/numbers", bytes.NewReader(reqBody))
	w := httptest.NewRecorder()

	h.CreateNumber(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestNumberHandler_GetNumbers(t *testing.T) {
	log := slog.New(slog.NewTextHandler(nil, nil))

	u := &mockUsecase{}
	h := NewNumberHandler(u, log)

	req := httptest.NewRequest(http.MethodGet, "/numbers", nil)
	w := httptest.NewRecorder()

	h.GetNumbers(w, req)

	var got listResponse
	err := json.NewDecoder(w.Body).Decode(&got)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, got.Numbers)
}
