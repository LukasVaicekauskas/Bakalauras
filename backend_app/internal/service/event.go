package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
)

type EventService struct {
	Repo   *db.EventRepository
	People *PersonService
}

type CreateEventInput struct {
	EventType string `json:"event_type"`
	DateText  string `json:"date_text"`
	Place     string `json:"place"`
	Notes     string `json:"notes"`
}

type EventPatch struct {
	EventType *string
	DateText  *string
	Place     *string
	Notes     *string
}

func (s *EventService) ListByPerson(ctx context.Context, treeID, personID string) ([]db.Event, error) {
	if _, err := s.People.Get(ctx, treeID, personID); err != nil {
		return nil, err
	}
	return s.Repo.ListByPerson(ctx, treeID, personID)
}

func (s *EventService) Get(ctx context.Context, treeID, id string) (db.Event, error) {
	e, err := s.Repo.Get(ctx, treeID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Event{}, ErrNotFound
	}
	return e, err
}

func (s *EventService) Create(ctx context.Context, treeID, personID string, in CreateEventInput) (db.Event, error) {
	p, err := s.People.Get(ctx, treeID, personID)
	if err != nil {
		return db.Event{}, err
	}
	et := strings.TrimSpace(in.EventType)
	if et == "" {
		return db.Event{}, errors.New(usermsg.EventTypeRequired)
	}
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	e := db.Event{
		ID: id, PersonID: personID, EventType: et,
		DateText: strings.TrimSpace(in.DateText), Place: strings.TrimSpace(in.Place),
		Notes: strings.TrimSpace(in.Notes), CreatedAt: now,
	}
	if err := validateEventDateText(e.DateText); err != nil {
		return db.Event{}, err
	}
	if err := validateEventDateLogic(e.EventType, e.DateText, p); err != nil {
		return db.Event{}, err
	}
	if err := s.Repo.Insert(ctx, e); err != nil {
		return db.Event{}, err
	}
	return s.Repo.Get(ctx, treeID, id)
}

func (s *EventService) Patch(ctx context.Context, treeID, id string, patch EventPatch) (db.Event, error) {
	e, err := s.Get(ctx, treeID, id)
	if err != nil {
		return db.Event{}, err
	}
	if patch.EventType != nil {
		e.EventType = strings.TrimSpace(*patch.EventType)
	}
	if patch.DateText != nil {
		e.DateText = strings.TrimSpace(*patch.DateText)
	}
	if patch.Place != nil {
		e.Place = strings.TrimSpace(*patch.Place)
	}
	if patch.Notes != nil {
		e.Notes = strings.TrimSpace(*patch.Notes)
	}
	p, err := s.People.Get(ctx, treeID, e.PersonID)
	if err != nil {
		return db.Event{}, err
	}
	if err := validateEventDateText(e.DateText); err != nil {
		return db.Event{}, err
	}
	if err := validateEventDateLogic(e.EventType, e.DateText, p); err != nil {
		return db.Event{}, err
	}
	if err := s.Repo.Update(ctx, treeID, e); err != nil {
		return db.Event{}, err
	}
	return s.Repo.Get(ctx, treeID, id)
}

func (s *EventService) Delete(ctx context.Context, treeID, id string) error {
	if _, err := s.Get(ctx, treeID, id); err != nil {
		return err
	}
	return s.Repo.Delete(ctx, treeID, id)
}

func validateEventDateText(dateText string) error {
	t := strings.TrimSpace(dateText)
	if t == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", t); err != nil {
		return fmt.Errorf("%s", usermsg.DateTextFormat)
	}
	return nil
}

func parsePersonRFC3339DateToUTCDate(ns sql.NullString) (*time.Time, error) {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil, nil
	}
	var t time.Time
	var err error
	if t, err = time.Parse(time.RFC3339Nano, ns.String); err != nil {
		t, err = time.Parse(time.RFC3339, ns.String)
		if err != nil {
			return nil, err
		}
	}
	d := time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
	return &d, nil
}

func yearsOldOnUTCDate(birth time.Time, on time.Time) int {
	years := on.Year() - birth.Year()
	if on.Month() < birth.Month() || (on.Month() == birth.Month() && on.Day() < birth.Day()) {
		years -= 1
	}
	return years
}

func validateEventDateLogic(eventType string, dateText string, person db.Person) error {
	eventType = strings.ToUpper(strings.TrimSpace(eventType))
	t := strings.TrimSpace(dateText)
	if t == "" {
		return nil
	}
	evDate, err := time.Parse("2006-01-02", t)
	if err != nil {
		return fmt.Errorf("%s", usermsg.DateTextFormat)
	}
	birth, err := parsePersonRFC3339DateToUTCDate(person.BirthDate)
	if err != nil {
		return fmt.Errorf("%s", usermsg.InvalidPersonBirthDate)
	}
	death, err := parsePersonRFC3339DateToUTCDate(person.DeathDate)
	if err != nil {
		return fmt.Errorf("%s", usermsg.InvalidPersonDeathDate)
	}

	if birth != nil && eventType != "BIRT" && evDate.Before(*birth) {
		return fmt.Errorf("%s", usermsg.EventDateAfterBirth)
	}
	if death != nil && eventType != "DEAT" && eventType != "BURI" && evDate.After(*death) {
		return fmt.Errorf("%s", usermsg.EventDateBeforeDeath)
	}
	if eventType == "BIRT" && death != nil && evDate.After(*death) {
		return fmt.Errorf("%s", usermsg.BirthEventAfterDeath)
	}
	if eventType == "DEAT" && birth != nil && evDate.Before(*birth) {
		return fmt.Errorf("%s", usermsg.DeathEventBeforeBirth)
	}
	if eventType == "BURI" && death != nil && evDate.Before(*death) {
		return fmt.Errorf("%s", usermsg.BurialEventBeforeDeath)
	}
	if eventType == "MARR" && birth != nil {
		if yearsOldOnUTCDate(*birth, evDate) < 18 {
			return fmt.Errorf("%s", usermsg.MarriageMinAge)
		}
	}
	return nil
}
