package handlerhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"log/slog"

	"github.com/GoArmGo/number-service/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type NumberHandler struct {
	usecase usecase.NumberUsecase
	logger  *slog.Logger
}

func NewNumberHandler(u usecase.NumberUsecase, logger *slog.Logger) *NumberHandler {
	return &NumberHandler{
		usecase: u,
		logger:  logger,
	}
}

// Запрос на добавление числа
type addRequest struct {
	Value int `json:"value"`
}

// Ответ с числами
type listResponse struct {
	Numbers []int `json:"numbers"`
}

// Добавление числа
func (h *NumberHandler) AddNumber(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req addRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request", "err", err)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	list, err := h.usecase.AddNumber(ctx, req.Value)
	if err != nil {
		h.logger.Error("usecase AddNumber failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := listResponse{Numbers: list}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("encode response failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}

// Получение всех чисел
func (h *NumberHandler) GetNumbers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	list, err := h.usecase.GetNumbers(ctx)
	if err != nil {
		h.logger.Error("usecase GetNumbers failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := listResponse{Numbers: list}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("encode response failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}

func (h *NumberHandler) CreateNumber(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number int `json:"number"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request", "err", err)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	nums, err := h.usecase.AddNumber(r.Context(), req.Number)
	if err != nil {
		h.logger.Error("usecase AddNumber failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nums)
}

// Регистрация маршрутов
func (h *NumberHandler) RegisterRoutes(r *chi.Mux) {
	r.Post("/numbers", h.AddNumber)
	r.Get("/numbers", h.GetNumbers)
}

// Ошибка для случая "нет данных" (по желанию)
func repositoryErrNoRows() error {
	return errors.New("no rows")
}
