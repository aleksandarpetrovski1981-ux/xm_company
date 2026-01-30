package events

import (
	"context"
	"time"

	"github.com/aleksandarpetrovski1981-ux/xm_company/internal"
	"github.com/jmoiron/sqlx"
)

// EventService handles event tracking
type EventService interface {
	CreateEvent(ctx context.Context, event *models.Event) error
}

// eventService implements EventService
type eventService struct {
	db *sqlx.DB
}

// NewEventService creates a new event service
func NewEventService(db *sqlx.DB) EventService {
	return &eventService{db: db}
}

// CreateEvent stores an event in the database
func (s *eventService) CreateEvent(ctx context.Context, event *models.Event) error {
	query := `
		INSERT INTO test.events (timestamp, url, method, request, response)
		VALUES ($1, $2, $3, $4, $5)
	`

	event.Timestamp = time.Now()

	_, err := s.db.ExecContext(
		ctx,
		query,
		event.Timestamp,
		event.URL,
		event.Method,
		event.Request,
		event.Response,
	)

	return err
}
