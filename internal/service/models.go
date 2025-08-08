package service

import (
	"errors"
	"time"
)

// ErrValidation сигнализирует об ошибке валидации входных данных
var ErrValidation = errors.New("validation error")

// CreateEventParams параметры для создания события
type CreateEventParams struct {
	UserID      int64     `json:"user_id"`
	Date        time.Time `json:"date"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
}

// UpdateEventParams параметры для обновления события
type UpdateEventParams struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Date        *time.Time `json:"date,omitempty"`
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
}

// DeleteEventParams параметры для удаления события
type DeleteEventParams struct {
	ID     int64 `json:"id"`
	UserID int64 `json:"user_id"`
}

// GetEventsParams параметры для получения событий
type GetEventsParams struct {
	UserID int64     `json:"user_id"`
	Date   time.Time `json:"date"`
}

// GetEventsForMonthParams параметры для получения событий за месяц
type GetEventsForMonthParams struct {
	UserID int64 `json:"user_id"`
	Year   int   `json:"year"`
	Month  int   `json:"month"`
}
