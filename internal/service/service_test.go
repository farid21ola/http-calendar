package service

import (
	"errors"
	"testing"
	"time"

	"http-calendar/internal/models"
	"http-calendar/internal/repository"
	"http-calendar/internal/repository/inmemory"
)

func TestCreateEvent(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		params  CreateEventParams
		wantErr error
	}{
		{"success", CreateEventParams{UserID: 1, Title: "t", Description: "d", Date: now}, nil},
		{"empty title", CreateEventParams{UserID: 1, Title: "", Date: now}, ErrValidation},
		{"invalid user", CreateEventParams{UserID: 0, Title: "t", Date: now}, ErrValidation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewEventService(inmemory.NewInMemoryRepository())
			ev, err := svc.CreateEvent(&tt.params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ev == nil || ev.ID == 0 || ev.UserID != tt.params.UserID || ev.Title != tt.params.Title {
				t.Fatalf("unexpected event: %#v", ev)
			}
		})
	}
}

func TestUpdateEvent(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		seed    func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error)
		wantErr error
	}{
		{
			name: "success",
			seed: func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error) {
				ev := &models.Event{UserID: 2, Title: "old", Description: "old", Date: now}
				if err := repo.CreateEvent(ev); err != nil {
					return UpdateEventParams{}, err
				}
				newTitle := "new"
				newDesc := "new"
				newDate := now.Add(time.Hour)
				return UpdateEventParams{ID: ev.ID, UserID: ev.UserID, Title: &newTitle, Description: &newDesc, Date: &newDate}, nil
			},
			wantErr: nil,
		},
		{
			name: "invalid id",
			seed: func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error) {
				t := "t"
				d := now
				return UpdateEventParams{ID: 0, UserID: 1, Title: &t, Date: &d}, nil
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty title",
			seed: func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error) {
				// seed existing event to reach title validation
				ev := &models.Event{UserID: 1, Title: "old", Date: now}
				if err := repo.CreateEvent(ev); err != nil {
					return UpdateEventParams{}, err
				}
				empty := ""
				d := now
				return UpdateEventParams{ID: ev.ID, UserID: ev.UserID, Title: &empty, Date: &d}, nil
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid user",
			seed: func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error) {
				t := "t"
				return UpdateEventParams{ID: 1, UserID: 0, Title: &t}, nil
			},
			wantErr: ErrValidation,
		},
		{
			name: "not found",
			seed: func(repo *inmemory.InMemoryRepository) (UpdateEventParams, error) {
				t := "t"
				d := now
				return UpdateEventParams{ID: 999, UserID: 1, Title: &t, Date: &d}, nil
			},
			wantErr: repository.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := inmemory.NewInMemoryRepository()
			svc := NewEventService(repo)
			params, err := tt.seed(repo)
			if err != nil {
				t.Fatalf("seed failed: %v", err)
			}
			_, err = svc.UpdateEvent(&params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDeleteEvent(t *testing.T) {
	tests := []struct {
		name    string
		seed    func(repo *inmemory.InMemoryRepository) DeleteEventParams
		wantErr error
	}{
		{"invalid id", func(repo *inmemory.InMemoryRepository) DeleteEventParams { return DeleteEventParams{ID: 0, UserID: 1} }, ErrValidation},
		{"invalid user", func(repo *inmemory.InMemoryRepository) DeleteEventParams { return DeleteEventParams{ID: 1, UserID: 0} }, ErrValidation},
		{"not found", func(repo *inmemory.InMemoryRepository) DeleteEventParams {
			return DeleteEventParams{ID: 123, UserID: 1}
		}, repository.ErrNotFound},
		{"success", func(repo *inmemory.InMemoryRepository) DeleteEventParams {
			ev := &models.Event{UserID: 3, Title: "t", Date: time.Now()}
			_ = repo.CreateEvent(ev)
			return DeleteEventParams{ID: ev.ID, UserID: ev.UserID}
		}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := inmemory.NewInMemoryRepository()
			svc := NewEventService(repo)
			params := tt.seed(repo)
			err := svc.DeleteEvent(&params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetEventsForDay(t *testing.T) {
	day := time.Date(2025, 9, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		params  GetEventsParams
		seed    func(repo *inmemory.InMemoryRepository)
		wantLen int
		wantErr error
	}{
		{"invalid user", GetEventsParams{UserID: 0, Date: day}, func(repo *inmemory.InMemoryRepository) {}, 0, ErrValidation},
		{"success", GetEventsParams{UserID: 7, Date: day}, func(repo *inmemory.InMemoryRepository) {
			_ = repo.CreateEvent(&models.Event{UserID: 7, Title: "a", Date: day})
			_ = repo.CreateEvent(&models.Event{UserID: 7, Title: "b", Date: day.Add(2 * time.Hour)})
			_ = repo.CreateEvent(&models.Event{UserID: 8, Title: "c", Date: day})
			_ = repo.CreateEvent(&models.Event{UserID: 7, Title: "d", Date: day.AddDate(0, 0, 1)})
		}, 2, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := inmemory.NewInMemoryRepository()
			svc := NewEventService(repo)
			tt.seed(repo)
			got, err := svc.GetEventsForDay(&tt.params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("unexpected length: got %d want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestGetEventsForWeek(t *testing.T) {
	start := time.Date(2025, 9, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		params  GetEventsParams
		seed    func(repo *inmemory.InMemoryRepository)
		wantLen int
		wantErr error
	}{
		{"invalid user", GetEventsParams{UserID: 0, Date: start}, func(repo *inmemory.InMemoryRepository) {}, 0, ErrValidation},
		{"success", GetEventsParams{UserID: 9, Date: start}, func(repo *inmemory.InMemoryRepository) {
			_ = repo.CreateEvent(&models.Event{UserID: 9, Title: "a", Date: start.Add(24 * time.Hour)})
			_ = repo.CreateEvent(&models.Event{UserID: 9, Title: "b", Date: start.Add(5 * 24 * time.Hour)})
			_ = repo.CreateEvent(&models.Event{UserID: 9, Title: "c", Date: start.Add(8 * 24 * time.Hour)})
			_ = repo.CreateEvent(&models.Event{UserID: 10, Title: "d", Date: start.Add(2 * 24 * time.Hour)})
		}, 2, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := inmemory.NewInMemoryRepository()
			svc := NewEventService(repo)
			tt.seed(repo)
			got, err := svc.GetEventsForWeek(&tt.params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("unexpected length: got %d want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestGetEventsForMonth(t *testing.T) {
	tests := []struct {
		name    string
		params  GetEventsForMonthParams
		seed    func(repo *inmemory.InMemoryRepository)
		wantLen int
		wantErr error
	}{
		{"invalid user", GetEventsForMonthParams{UserID: 0, Year: 2025, Month: 9}, func(repo *inmemory.InMemoryRepository) {}, 0, ErrValidation},
		{"invalid year", GetEventsForMonthParams{UserID: 1, Year: 1800, Month: 9}, func(repo *inmemory.InMemoryRepository) {}, 0, ErrValidation},
		{"invalid month", GetEventsForMonthParams{UserID: 1, Year: 2025, Month: 13}, func(repo *inmemory.InMemoryRepository) {}, 0, ErrValidation},
		{"success", GetEventsForMonthParams{UserID: 3, Year: 2025, Month: 9}, func(repo *inmemory.InMemoryRepository) {
			_ = repo.CreateEvent(&models.Event{UserID: 3, Title: "a", Date: time.Date(2025, 9, 10, 12, 0, 0, 0, time.UTC)})
			_ = repo.CreateEvent(&models.Event{UserID: 3, Title: "b", Date: time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC)})
		}, 1, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := inmemory.NewInMemoryRepository()
			svc := NewEventService(repo)
			tt.seed(repo)
			got, err := svc.GetEventsForMonth(&tt.params)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("unexpected length: got %d want %d", len(got), tt.wantLen)
			}
		})
	}
}
