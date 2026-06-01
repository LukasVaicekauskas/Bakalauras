package db

import (
	"context"
	"database/sql"
)

type EventRepository struct {
	db DBTX
}

func NewEventRepository(db DBTX) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) WithTx(tx *sql.Tx) *EventRepository {
	return &EventRepository{db: tx}
}

const insertEvent = `INSERT INTO events (id, person_id, event_type, date_text, place, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`

func (r *EventRepository) Insert(ctx context.Context, e Event) error {
	_, err := r.db.ExecContext(ctx, insertEvent,
		e.ID, e.PersonID, e.EventType, e.DateText, e.Place, e.Notes, e.CreatedAt)
	return err
}

const listEventsByPersonQ = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.person_id = $1 AND p.tree_id = $2
ORDER BY LOWER(e.date_text), e.created_at`

func (r *EventRepository) ListByPerson(ctx context.Context, treeID, personID string) ([]Event, error) {
	rows, err := r.db.QueryContext(ctx, listEventsByPersonQ, personID, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var ev Event
		if err := rows.Scan(
			&ev.ID, &ev.PersonID, &ev.EventType, &ev.DateText, &ev.Place, &ev.Notes, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

const listEventsByTreeQ = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE p.tree_id = $1
ORDER BY e.person_id, LOWER(e.event_type), LOWER(e.date_text), e.created_at`

func (r *EventRepository) ListByTree(ctx context.Context, treeID string) ([]Event, error) {
	rows, err := r.db.QueryContext(ctx, listEventsByTreeQ, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var ev Event
		if err := rows.Scan(
			&ev.ID, &ev.PersonID, &ev.EventType, &ev.DateText, &ev.Place, &ev.Notes, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

const getEventQ = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.id = $1 AND p.tree_id = $2
LIMIT 1`

func (r *EventRepository) Get(ctx context.Context, treeID, id string) (Event, error) {
	row := r.db.QueryRowContext(ctx, getEventQ, id, treeID)
	var ev Event
	err := row.Scan(
		&ev.ID, &ev.PersonID, &ev.EventType, &ev.DateText, &ev.Place, &ev.Notes, &ev.CreatedAt,
	)
	return ev, err
}

const updateEvent = `
UPDATE events e SET event_type = $1, date_text = $2, place = $3, notes = $4
FROM people p
WHERE e.id = $5 AND e.person_id = p.id AND p.tree_id = $6`

func (r *EventRepository) Update(ctx context.Context, treeID string, e Event) error {
	_, err := r.db.ExecContext(ctx, updateEvent, e.EventType, e.DateText, e.Place, e.Notes, e.ID, treeID)
	return err
}

const deleteEvent = `
DELETE FROM events e
USING people p
WHERE e.id = $1 AND e.person_id = p.id AND p.tree_id = $2`

func (r *EventRepository) Delete(ctx context.Context, treeID, id string) error {
	_, err := r.db.ExecContext(ctx, deleteEvent, id, treeID)
	return err
}
