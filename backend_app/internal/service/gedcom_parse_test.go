package service

import (
	"strings"
	"testing"
	"time"

	"familytree/backend/internal/db"

	"github.com/iand/gedcom"
)

func TestParseFlexibleDate(t *testing.T) {
	_, err := parseFlexibleDate("")
	if err == nil {
		t.Fatal("empty")
	}
	for _, tc := range []struct{ in, layout string }{
		{"15 JAN 1990", ""},
		{"1990-01-15", ""},
		{"1990-01", ""},
		{"1990", ""},
	} {
		tm, err := parseFlexibleDate(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if tm.Year() != 1990 {
			t.Fatalf("%q -> year %d", tc.in, tm.Year())
		}
	}
	if _, err := parseFlexibleDate("not a date"); err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeGedcomDate(t *testing.T) {
	got := normalizeGedcomDate("15 JAN 1990")
	if !strings.Contains(got, "Jan") {
		t.Fatal(got)
	}
	if normalizeGedcomDate("1990") != "1990" {
		t.Fatal("non-3-field passthrough")
	}
}

func TestIsGedcomLetterTag(t *testing.T) {
	if !isGedcomLetterTag("BIRT") || !isGedcomLetterTag("NOTE") {
		t.Fatal("valid tags")
	}
	if isGedcomLetterTag("BI") || isGedcomLetterTag("birT") || isGedcomLetterTag("BIRTT") {
		t.Fatal("invalid")
	}
}

func TestRfc3339ToGedcomDate(t *testing.T) {
	s := rfc3339ToGedcomDate("1990-03-05T00:00:00Z")
	if !strings.Contains(s, "1990") || !strings.Contains(s, "MAR") {
		t.Fatal(s)
	}
	if rfc3339ToGedcomDate("garbage") != "garbage" {
		t.Fatal("fallback trim")
	}
}

func TestGenderToSex(t *testing.T) {
	if genderToSex(GenderMale) != "M" || genderToSex(GenderFemale) != "F" {
		t.Fatal()
	}
	if genderToSex(GenderUnknown) != "U" {
		t.Fatal()
	}
}

func TestAppendUnique_and_isParentRelType(t *testing.T) {
	xs := []string{"a"}
	xs = appendUnique(xs, "a")
	if len(xs) != 1 {
		t.Fatal(xs)
	}
	xs = appendUnique(xs, "b")
	if len(xs) != 2 {
		t.Fatal(xs)
	}
	if !isParentRelType(RelParentChild) || !isParentRelType(RelMotherChild) {
		t.Fatal()
	}
	if isParentRelType(RelSpouse) {
		t.Fatal()
	}
}

func TestEventDateToDBString_and_gedcomDateToNull(t *testing.T) {
	if eventDateToDBString("") != "" {
		t.Fatal()
	}
	out := eventDateToDBString("15 JAN 1990")
	if _, err := time.Parse(time.RFC3339, out); err != nil {
		t.Fatalf("%q: %v", out, err)
	}
	if gedcomDateToNull("").Valid {
		t.Fatal()
	}
	if gedcomDateToNull("nope").Valid {
		t.Fatal()
	}
}

func TestXrefOf(t *testing.T) {
	m := map[string]string{"@I1@": "p1"}
	ind := &gedcom.IndividualRecord{Xref: "@I1@"}
	if xrefOf(ind, m) != "p1" {
		t.Fatal()
	}
	if xrefOf(nil, m) != "" {
		t.Fatal()
	}
}

func TestAppendCitationXrefsToNotes(t *testing.T) {
	cites := []*gedcom.CitationRecord{{Source: &gedcom.SourceRecord{Xref: "@S1@"}}}
	got := appendCitationXrefsToNotes("base", cites)
	if !strings.Contains(got, "base") || !strings.Contains(got, "@S1@") {
		t.Fatal(got)
	}
	if appendCitationXrefsToNotes("x", nil) != "x" {
		t.Fatal()
	}
}

func TestIndividualToPerson(t *testing.T) {
	ind := &gedcom.IndividualRecord{
		Xref: "@I1@",
		Name: []*gedcom.NameRecord{{Name: "John /Doe/"}},
		Sex:  "M",
		Event: []*gedcom.EventRecord{
			{Tag: "BIRT", Date: "10 FEB 2000"},
			{Tag: "DEAT", Date: "1 JAN 2010"},
		},
		Note: []*gedcom.NoteRecord{{Note: "hello"}},
	}
	p := individualToPerson(ind)
	if p.GivenName != "John" || p.FamilyName != "Doe" {
		t.Fatalf("%+v", p)
	}
	if p.Gender != GenderMale || !p.BirthDate.Valid || !p.DeathDate.Valid {
		t.Fatalf("%+v", p)
	}
	if !strings.Contains(p.Notes, "hello") {
		t.Fatal(p.Notes)
	}
}

func TestAssignHusbWife(t *testing.T) {
	ia := &gedcom.IndividualRecord{Xref: "@I1@"}
	ib := &gedcom.IndividualRecord{Xref: "@I2@"}
	pa := db.Person{Gender: GenderMale}
	pb := db.Person{Gender: GenderFemale}
	h, w := assignHusbWife(ia, pa, ib, pb)
	if h != ia || w != ib {
		t.Fatal("male/female ordering")
	}
	h, w = assignHusbWife(ib, pb, ia, pa)
	if h != ia || w != ib {
		t.Fatal("symmetric male first")
	}
	ua := db.Person{Gender: GenderUnknown}
	ub := db.Person{Gender: GenderUnknown}
	h, w = assignHusbWife(ia, ua, ib, ub)
	if (h != ia || w != ib) && (h != ib || w != ia) {
		t.Fatal("unknown tie-break")
	}
}

func TestIndividualEventsAll(t *testing.T) {
	ind := &gedcom.IndividualRecord{
		Event:     []*gedcom.EventRecord{{Tag: "BIRT"}},
		Attribute: []*gedcom.EventRecord{{Tag: "OCCU"}},
	}
	all := individualEventsAll(ind)
	if len(all) != 2 {
		t.Fatal(len(all))
	}
}
