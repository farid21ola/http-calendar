package router

import (
	"net/http"

	"http-calendar/internal/handlers"
	"http-calendar/internal/middleware"
	"http-calendar/internal/service"
)

// NewRouter настраивает и возвращает http.Handler с маршрутами приложения
func NewRouter(eventService *service.EventService) http.Handler {
	mux := http.NewServeMux()

	eventHandler := handlers.NewEventHandler(eventService)

	mux.HandleFunc("/create_event", eventHandler.CreateEvent)
	mux.HandleFunc("/update_event", eventHandler.UpdateEvent)
	mux.HandleFunc("/delete_event", eventHandler.DeleteEvent)
	mux.HandleFunc("/events_for_day", eventHandler.GetEventsForDay)
	mux.HandleFunc("/events_for_week", eventHandler.GetEventsForWeek)
	mux.HandleFunc("/events_for_month", eventHandler.GetEventsForMonth)

	// Wrap with middleware
	return middleware.LoggingMiddleware(mux)
}
