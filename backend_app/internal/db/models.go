package db

import "database/sql"

// User is a registered account (password never exposed in JSON).
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

// FamilyTree belongs to one user; people belong to a tree; relationships, attachments, and events reference people.
type FamilyTree struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type Person struct {
	ID         string `json:"id"`
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
	Gender     int    `json:"gender"`
	BirthDate  sql.NullString
	DeathDate  sql.NullString
	Notes      string `json:"notes"`
	PhotoPath  string `json:"photo_path"`
}

// PersonJSON is used for API JSON encoding of nullable dates (RFC3339 strings).
type PersonJSON struct {
	ID         string  `json:"id"`
	GivenName  string  `json:"given_name"`
	FamilyName string  `json:"family_name"`
	Gender     int     `json:"gender"`
	BirthDate  *string `json:"birth_date"`
	DeathDate  *string `json:"death_date"`
	Notes      string  `json:"notes"`
	PhotoPath  string  `json:"photo_path"`
}

func PersonToJSON(p Person) PersonJSON {
	j := PersonJSON{
		ID: p.ID, GivenName: p.GivenName, FamilyName: p.FamilyName,
		Gender: p.Gender, Notes: p.Notes, PhotoPath: p.PhotoPath,
	}
	if p.BirthDate.Valid {
		j.BirthDate = &p.BirthDate.String
	}
	if p.DeathDate.Valid {
		j.DeathDate = &p.DeathDate.String
	}
	return j
}

type Relationship struct {
	ID             string `json:"id"`
	SourcePersonID string `json:"source_person_id"`
	TargetPersonID string `json:"target_person_id"`
	Type           int    `json:"type"`
}

// Attachment is a file linked to a person; stored_relative_path is under the media root.
type Attachment struct {
	ID                 string `json:"id"`
	PersonID           string `json:"person_id"`
	OriginalName       string `json:"original_name"`
	StoredRelativePath string `json:"stored_relative_path"`
	MimeType           string `json:"mime_type"`
	Description        string `json:"description"`
	CreatedAt          string `json:"created_at"`
}

// Event is a life event for one person.
type Event struct {
	ID        string `json:"id"`
	PersonID  string `json:"person_id"`
	EventType string `json:"event_type"`
	DateText  string `json:"date_text"`
	Place     string `json:"place"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"created_at"`
}
