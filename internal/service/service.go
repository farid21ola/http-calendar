package service

import (
	"fmt"
	"http-calendar/internal/models"
	"http-calendar/internal/repository"
	"time"
)

// EventService предоставляет бизнес-логику для работы с событиями
type EventService struct {
	eventRepo repository.EventRepository
}

// NewEventService создает новый экземпляр сервиса событий
func NewEventService(eventRepo repository.EventRepository) *EventService {
	return &EventService{
		eventRepo: eventRepo,
	}
}

// CreateEvent создает новое событие
func (s *EventService) CreateEvent(req *CreateEventParams) (*models.Event, error) {
	if req.Title == "" {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "event title cannot be empty")
	}

	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	event := &models.Event{
		UserID:      req.UserID,
		Date:        req.Date,
		Title:       req.Title,
		Description: req.Description,
	}

	err := s.eventRepo.CreateEvent(event)
	if err != nil {
		return nil, err
	}

	return event, nil
}

// UpdateEvent обновляет существующее событие
func (s *EventService) UpdateEvent(req *UpdateEventParams) (*models.Event, error) {
	if req.ID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid event ID")
	}
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	// Получаем текущую версию
	current, err := s.eventRepo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if current.UserID != req.UserID {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	// Мержим только переданные поля
	if req.Title != nil {
		if *req.Title == "" {
			return nil, fmt.Errorf("%w: %s", ErrValidation, "event title cannot be empty")
		}
		current.Title = *req.Title
	}
	if req.Description != nil {
		current.Description = *req.Description
	}
	if req.Date != nil {
		current.Date = *req.Date
	}

	if err := s.eventRepo.UpdateEvent(current); err != nil {
		return nil, err
	}
	return current, nil
}

// DeleteEvent удаляет событие
func (s *EventService) DeleteEvent(req *DeleteEventParams) error {
	if req.ID <= 0 {
		return fmt.Errorf("%w: %s", ErrValidation, "invalid event ID")
	}

	if req.UserID <= 0 {
		return fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	return s.eventRepo.DeleteEvent(req.ID)
}

// GetEventsForDay возвращает события на указанный день
func (s *EventService) GetEventsForDay(req *GetEventsParams) ([]models.Event, error) {
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	return s.eventRepo.GetEventsForDay(req.UserID, req.Date)
}

// GetEventsForWeek возвращает события на неделю, начиная с указанной даты
func (s *EventService) GetEventsForWeek(req *GetEventsParams) ([]models.Event, error) {
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	return s.eventRepo.GetEventsForWeek(req.UserID, req.Date)
}

// GetEventsForMonth возвращает события на указанный месяц
func (s *EventService) GetEventsForMonth(req *GetEventsForMonthParams) ([]models.Event, error) {
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid user ID")
	}

	if req.Year < 1900 || req.Year > 2100 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid year")
	}

	if req.Month < 1 || req.Month > 12 {
		return nil, fmt.Errorf("%w: %s", ErrValidation, "invalid month")
	}

	return s.eventRepo.GetEventsForMonth(req.UserID, req.Year, time.Month(req.Month))
}
