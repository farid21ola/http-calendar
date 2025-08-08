package inmemory

import (
	"http-calendar/internal/models"
	"http-calendar/internal/repository"
	"sync"
	"time"
)

// InMemoryRepository реализует EventRepository для хранения в памяти
type InMemoryRepository struct {
	events map[int64]*models.Event
	mutex  sync.RWMutex
	nextID int64
}

// NewInMemoryRepository создает новый экземпляр in-memory репозитория
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		events: make(map[int64]*models.Event),
		nextID: 1,
	}
}

// GetByID возвращает событие по ID
func (r *InMemoryRepository) GetByID(id int64) (*models.Event, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	ev, ok := r.events[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	evCopy := *ev
	return &evCopy, nil
}

// CreateEvent создает новое событие
func (r *InMemoryRepository) CreateEvent(event *models.Event) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	event.ID = r.nextID
	r.nextID++

	eventCopy := *event
	r.events[event.ID] = &eventCopy

	return nil
}

// UpdateEvent обновляет существующее событие
func (r *InMemoryRepository) UpdateEvent(event *models.Event) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.events[event.ID]; !exists {
		return repository.ErrNotFound
	}

	eventCopy := *event
	r.events[event.ID] = &eventCopy

	return nil
}

// DeleteEvent удаляет событие по ID
func (r *InMemoryRepository) DeleteEvent(id int64) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.events[id]; !exists {
		return repository.ErrNotFound
	}

	delete(r.events, id)
	return nil
}

// GetEventsForDay возвращает все события пользователя на указанную дату
func (r *InMemoryRepository) GetEventsForDay(userID int64, date time.Time) ([]models.Event, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var events []models.Event
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	for _, event := range r.events {
		if event.UserID == userID &&
			event.Date.After(startOfDay) &&
			event.Date.Before(endOfDay) {
			events = append(events, *event)
		}
	}

	return events, nil
}

// GetEventsForWeek возвращает все события пользователя на неделю, начиная с указанной даты
func (r *InMemoryRepository) GetEventsForWeek(userID int64, startDate time.Time) ([]models.Event, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var events []models.Event
	startOfWeek := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())
	endOfWeek := startOfWeek.AddDate(0, 0, 7)

	for _, event := range r.events {
		if event.UserID == userID &&
			event.Date.After(startOfWeek) &&
			event.Date.Before(endOfWeek) {
			events = append(events, *event)
		}
	}

	return events, nil
}

// GetEventsForMonth возвращает все события пользователя на указанный месяц
func (r *InMemoryRepository) GetEventsForMonth(userID int64, year int, month time.Month) ([]models.Event, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var events []models.Event
	startOfMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	for _, event := range r.events {
		if event.UserID == userID &&
			event.Date.After(startOfMonth) &&
			event.Date.Before(endOfMonth) {
			events = append(events, *event)
		}
	}

	return events, nil
}
