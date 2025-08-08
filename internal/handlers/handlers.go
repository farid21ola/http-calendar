package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"http-calendar/internal/repository"
	"http-calendar/internal/service"

	"go.uber.org/zap"
)

// EventHandler обрабатывает HTTP-запросы для работы с событиями
type EventHandler struct {
	eventService *service.EventService
}

// NewEventHandler создает новый экземпляр хэндлера событий
func NewEventHandler(eventService *service.EventService) *EventHandler {
	return &EventHandler{
		eventService: eventService,
	}
}

// CreateEvent обрабатывает POST /create_event
func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	var req service.CreateEventParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		zap.S().Errorf("failed to decode request: %v", err)
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	event, err := h.eventService.CreateEvent(&req)
	if err != nil {
		zap.S().Errorf("failed to create event: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, event)
}

// UpdateEvent обрабатывает POST /update_event
func (h *EventHandler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	var req service.UpdateEventParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		zap.S().Errorf("failed to decode request: %v", err)
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	event, err := h.eventService.UpdateEvent(&req)
	if err != nil {
		zap.S().Errorf("failed to update event: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, event)
}

// DeleteEvent обрабатывает POST /delete_event
func (h *EventHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	var req service.DeleteEventParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		zap.S().Errorf("failed to decode request: %v", err)
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	err := h.eventService.DeleteEvent(&req)
	if err != nil {
		zap.S().Errorf("failed to delete event: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, "event deleted successfully")
}

// GetEventsForDay обрабатывает GET /events_for_day
func (h *EventHandler) GetEventsForDay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	dateStr := r.URL.Query().Get("date")

	if userIDStr == "" || dateStr == "" {
		writeError(w, http.StatusBadRequest, "parameters user_id and date are required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date format (use YYYY-MM-DD)")
		return
	}

	req := &service.GetEventsParams{
		UserID: userID,
		Date:   date,
	}

	events, err := h.eventService.GetEventsForDay(req)
	if err != nil {
		zap.S().Errorf("failed to get events for day: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, events)
}

// GetEventsForWeek обрабатывает GET /events_for_week
func (h *EventHandler) GetEventsForWeek(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	dateStr := r.URL.Query().Get("date")

	if userIDStr == "" || dateStr == "" {
		writeError(w, http.StatusBadRequest, "parameters user_id and date are required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date format (use YYYY-MM-DD)")
		return
	}

	req := &service.GetEventsParams{
		UserID: userID,
		Date:   date,
	}

	events, err := h.eventService.GetEventsForWeek(req)
	if err != nil {
		zap.S().Errorf("failed to get events for week: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, events)
}

// GetEventsForMonth обрабатывает GET /events_for_month
func (h *EventHandler) GetEventsForMonth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")

	if userIDStr == "" || yearStr == "" || monthStr == "" {
		writeError(w, http.StatusBadRequest, "parameters user_id, year and month are required")
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid year")
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid month")
		return
	}

	req := &service.GetEventsForMonthParams{
		UserID: userID,
		Year:   year,
		Month:  month,
	}

	events, err := h.eventService.GetEventsForMonth(req)
	if err != nil {
		zap.S().Errorf("failed to get events for month: %v", err)
		classifyAndWriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, events)
}

// classifyAndWriteError определяет код ответа по типу ошибки и пишет JSON
func classifyAndWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"result": payload})
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
