package repository

import (
	"errors"
	"http-calendar/internal/models"
	"time"
)

// EventRepository определяет интерфейс для работы с событиями
type EventRepository interface {
	GetByID(id int64) (*models.Event, error)
	CreateEvent(event *models.Event) error
	UpdateEvent(event *models.Event) error
	DeleteEvent(id int64) error
	GetEventsForDay(userID int64, date time.Time) ([]models.Event, error)
	GetEventsForWeek(userID int64, startDate time.Time) ([]models.Event, error)
	GetEventsForMonth(userID int64, year int, month time.Month) ([]models.Event, error)
}

// ErrNotFound сигнализирует, что сущность не найдена в хранилище
var ErrNotFound = errors.New("not found")
