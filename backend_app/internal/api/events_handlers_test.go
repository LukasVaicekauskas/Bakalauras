package api

import (
	"testing"

	"familytree/backend/internal/db"
)

func TestEventToJSON(t *testing.T) {
	e := db.Event{
		ID: "e1", PersonID: "p1", EventType: "BIRT", DateText: "2000-01-01",
		Place: "here", Notes: "n", CreatedAt: "c",
	}
	j := eventToJSON(e)
	if j.ID != "e1" || j.PersonID != "p1" || j.EventType != "BIRT" || j.Notes != "n" {
		t.Fatalf("%+v", j)
	}
}
