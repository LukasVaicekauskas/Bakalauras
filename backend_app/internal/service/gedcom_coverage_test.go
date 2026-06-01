package service

import (
	"bytes"
	"context"
	"database/sql"
	"strings"
	"testing"

	"familytree/backend/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/iand/gedcom"
)

const qInsertEvent = `INSERT INTO events (id, person_id, event_type, date_text, place, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`

const qListEventsByTree = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE p.tree_id = $1
ORDER BY e.person_id, LOWER(e.event_type), LOWER(e.date_text), e.created_at`

func personScanRow(id, given, fam string, gender int) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow(id, given, fam, gender, nil, nil, "", "")
}

func newGedcomService(t *testing.T, raw *sql.DB) *GedcomService {
	t.Helper()
	store := db.New(raw)
	return &GedcomService{
		Events:        store.Events,
		People:        &PersonService{Repo: store.People, Attachments: store.Attachments, DB: raw},
		Relationships: &RelationshipService{Relationships: store.Relationships, People: store.People},
	}
}

func expectEmptyTreeForImport(mock sqlmock.Sqlmock, treeID string) {
	mock.ExpectQuery(qListPeople).WithArgs(treeID).WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}),
	)
	mock.ExpectQuery(qListRelationships).WithArgs(treeID).WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
}

func encodeDoc(t *testing.T, doc *gedcom.Gedcom) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := gedcom.NewEncoder(&buf).Encode(doc); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestGedcomTagForEventType(t *testing.T) {
	tag, q := gedcomTagForEventType("")
	if tag != "EVEN" || q != "" {
		t.Fatalf("empty: %q %q", tag, q)
	}
	tag, q = gedcomTagForEventType("  birt  ")
	if tag != "BIRT" || q != "" {
		t.Fatalf("birt: %q %q", tag, q)
	}
	tag, q = gedcomTagForEventType("Custom role")
	if tag != "EVEN" || q != "Custom role" {
		t.Fatalf("custom: %q %q", tag, q)
	}
}

func TestDateTextToGedcomDate(t *testing.T) {
	if dateTextToGedcomDate("") != "" {
		t.Fatal()
	}
	out := dateTextToGedcomDate("15 JAN 1990")
	if !strings.Contains(out, "1990") || !strings.Contains(out, "JAN") {
		t.Fatal(out)
	}
	if dateTextToGedcomDate("  free text  ") != "free text" {
		t.Fatal(dateTextToGedcomDate("  free text  "))
	}
}

func TestEventToGedcomEvent(t *testing.T) {
	row := &db.Event{
		EventType: "MARR",
		DateText:  "1 JAN 2000",
		Place:     "Vilnius",
		Notes:     "n",
	}
	ev := eventToGedcomEvent(row)
	if ev.Tag != "MARR" || ev.Place.Name != "Vilnius" || len(ev.Citation) != 0 {
		t.Fatalf("%+v", ev)
	}

	row2 := &db.Event{EventType: "EVEN", Notes: "TYPE: grad\n\nrest", DateText: "x"}
	ev2 := eventToGedcomEvent(row2)
	if ev2.Tag != "EVEN" || ev2.Type != "grad" || len(ev2.Note) == 0 || !strings.Contains(ev2.Note[0].Note, "rest") {
		t.Fatalf("%+v", ev2)
	}
}

func TestBuildIndividual_personDatesAndRows(t *testing.T) {
	p := db.Person{
		GivenName:  "Ann",
		FamilyName: "Lee",
		Gender:     GenderFemale,
		BirthDate:  sql.NullString{String: "1991-06-01T00:00:00Z", Valid: true},
		DeathDate:  sql.NullString{String: "2020-01-01T00:00:00Z", Valid: true},
		Notes:      "bio",
	}
	evRows := []db.Event{
		{EventType: "BIRT", DateText: "from-event"},
		{EventType: "DEAT", DateText: "from-deat"},
	}
	ind := buildIndividual(p, "I1", evRows)
	if len(ind.Event) != 2 {
		t.Fatalf("expected only row events when BIRT/DEAT rows exist, got %d", len(ind.Event))
	}
	p2 := db.Person{GivenName: "Bob", FamilyName: "Noe", Gender: GenderMale,
		BirthDate: sql.NullString{String: "2000-01-01T00:00:00Z", Valid: true}}
	ind2 := buildIndividual(p2, "I2", nil)
	if len(ind2.Event) != 1 || ind2.Event[0].Tag != "BIRT" {
		t.Fatalf("%+v", ind2.Event)
	}
	if len(ind.Note) != 1 || ind.Note[0].Note != "bio" {
		t.Fatalf("notes %+v", ind.Note)
	}
}

func TestGedcomEventToDB_variants(t *testing.T) {
	now := "2021-01-01T00:00:00Z"
	e := gedcomEventToDB(&gedcom.EventRecord{
		Tag:  "",
		Date: "15 JAN 2005",
		Place: gedcom.PlaceRecord{Name: " P "},
		Note: []*gedcom.NoteRecord{{Note: " hello "}},
	}, "pid", "", now)
	if e.EventType != "" {
		t.Fatal(e.EventType)
	}

	e2 := gedcomEventToDB(&gedcom.EventRecord{
		Tag: "EVEN", Type: "graduation party",
	}, "p2", "EVEN", now)
	if e2.EventType != "EVEN" || !strings.Contains(e2.Notes, "TYPE: graduation party") {
		t.Fatalf("%+v", e2)
	}

	e3 := gedcomEventToDB(&gedcom.EventRecord{
		Tag: "EVEN", Type: "RESI",
	}, "p3", "EVEN", now)
	if e3.EventType != "RESI" {
		t.Fatal(e3.EventType)
	}

	src := &gedcom.SourceRecord{Xref: "@S1@"}
	e4 := gedcomEventToDB(&gedcom.EventRecord{
		Tag: "BIRT", Date: "2000",
		Citation: []*gedcom.CitationRecord{{Source: src}},
	}, "p4", "BIRT", now)
	if !strings.Contains(e4.Notes, "@S1@") || !strings.Contains(e4.Notes, "GEDCOM šaltinio nuoroda") {
		t.Fatalf("%+v", e4)
	}
}

func TestEventDateToDBString_unparsedPassthrough(t *testing.T) {
	if eventDateToDBString("  circa 1900  ") != "circa 1900" {
		t.Fatal(eventDateToDBString("  circa 1900  "))
	}
}

func TestAppendCitationXrefsToNotes_fullXref(t *testing.T) {
	cites := []*gedcom.CitationRecord{{Source: &gedcom.SourceRecord{Xref: "@S9@"}}}
	got := appendCitationXrefsToNotes("", cites)
	if !strings.Contains(got, "@S9@") {
		t.Fatal(got)
	}
}

func TestAssignHusbWife_bothFemale(t *testing.T) {
	ia := &gedcom.IndividualRecord{Xref: "@I1@"}
	ib := &gedcom.IndividualRecord{Xref: "@I2@"}
	pa := db.Person{Gender: GenderFemale}
	pb := db.Person{Gender: GenderFemale}
	h, w := assignHusbWife(ia, pa, ib, pb)
	if ia.Xref < ib.Xref {
		if h != ia || w != ib {
			t.Fatal("xref ordering")
		}
	} else {
		if h != ib || w != ia {
			t.Fatal("xref ordering swap")
		}
	}
}

func TestImport_sourcesOnly_noIndividuals(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	doc := &gedcom.Gedcom{
		Header: &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Source: []*gedcom.SourceRecord{{Xref: "@S1@", Title: "Book"}},
	}
	st, err := svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if st.PeopleCreated != 0 || st.EventsCreated != 0 {
		t.Fatalf("%+v", st)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImport_onePerson_evenEvent(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Pat", "Lee", GenderFemale, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertEvent).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "GRAD", sqlmock.AnyArg(), "", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	i1 := &gedcom.IndividualRecord{
		Xref: "@I1@",
		Name: []*gedcom.NameRecord{{Name: "Pat /Lee/"}},
		Sex:  "F",
		Event: []*gedcom.EventRecord{
			{Tag: "EVEN", Type: "GRAD", Date: "15 JUN 2005"},
		},
	}
	doc := &gedcom.Gedcom{
		Header:     &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Individual: []*gedcom.IndividualRecord{i1},
	}
	st, err := svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if st.PeopleCreated != 1 || st.EventsCreated != 1 {
		t.Fatalf("%+v", st)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImport_twoPeopleSpouseAndMarrFamilyEvent(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "H", "M", GenderMale, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "W", "F", GenderFemale, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("h1", "H", "M", GenderMale))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("w1", "W", "F", GenderFemale))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("h1", "H", "M", GenderMale))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("w1", "W", "F", GenderFemale))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelSpouse).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelSpouse).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectExec(qInsertEvent).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "MARR", sqlmock.AnyArg(), "City", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertEvent).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "MARR", sqlmock.AnyArg(), "City", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	h := &gedcom.IndividualRecord{Xref: "@I1@", Name: []*gedcom.NameRecord{{Name: "H /M/"}}, Sex: "M"}
	w := &gedcom.IndividualRecord{Xref: "@I2@", Name: []*gedcom.NameRecord{{Name: "W /F/"}}, Sex: "F"}
	fam := &gedcom.FamilyRecord{
		Xref:    "@F1@",
		Husband: h,
		Wife:    w,
		Event: []*gedcom.EventRecord{{
			Tag: "MARR", Date: "1 JAN 2000", Place: gedcom.PlaceRecord{Name: "City"},
		}},
	}
	doc := &gedcom.Gedcom{
		Header:     &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Individual: []*gedcom.IndividualRecord{h, w},
		Family:     []*gedcom.FamilyRecord{fam},
	}
	st, err := svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if st.SpouseLinks != 1 || st.FamilyEventsCreated != 2 {
		t.Fatalf("%+v", st)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImport_motherChildOnly(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Mom", "X", GenderFemale, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Kid", "Y", GenderUnknown, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("mom", "Mom", "X", GenderFemale))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("mom", "Mom", "X", GenderFemale))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("kid", "Kid", "Y", GenderUnknown))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelMotherChild).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mom := &gedcom.IndividualRecord{Xref: "@I1@", Name: []*gedcom.NameRecord{{Name: "Mom /X/"}}, Sex: "F"}
	kid := &gedcom.IndividualRecord{Xref: "@I2@", Name: []*gedcom.NameRecord{{Name: "Kid /Y/"}}}
	fam := &gedcom.FamilyRecord{
		Xref: "@F1@",
		Wife: mom,
		Child: []*gedcom.IndividualRecord{kid},
	}
	doc := &gedcom.Gedcom{
		Header:     &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Individual: []*gedcom.IndividualRecord{mom, kid},
		Family:     []*gedcom.FamilyRecord{fam},
	}
	st, err := svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if st.ParentLinks != 1 {
		t.Fatalf("%+v", st)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImport_fatherChildOnly(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Dad", "X", GenderMale, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Kid", "Y", GenderUnknown, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("dad", "Dad", "X", GenderMale))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("dad", "Dad", "X", GenderMale))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("kid", "Kid", "Y", GenderUnknown))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelFatherChild).
		WillReturnResult(sqlmock.NewResult(0, 1))

	dad := &gedcom.IndividualRecord{Xref: "@I1@", Name: []*gedcom.NameRecord{{Name: "Dad /X/"}}, Sex: "M"}
	kid := &gedcom.IndividualRecord{Xref: "@I2@", Name: []*gedcom.NameRecord{{Name: "Kid /Y/"}}}
	fam := &gedcom.FamilyRecord{
		Xref:    "@F1@",
		Husband: dad,
		Child:   []*gedcom.IndividualRecord{kid},
	}
	doc := &gedcom.Gedcom{
		Header:     &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Individual: []*gedcom.IndividualRecord{dad, kid},
		Family:     []*gedcom.FamilyRecord{fam},
	}
	st, err := svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if st.ParentLinks != 1 {
		t.Fatalf("%+v", st)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImport_siblingOnlyFamily(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	expectEmptyTreeForImport(mock, "t1")

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "A", "One", GenderUnknown, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "B", "Two", GenderUnknown, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("a1", "A", "One", GenderUnknown))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("b1", "B", "Two", GenderUnknown))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("a1", "A", "One", GenderUnknown))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(personScanRow("b1", "B", "Two", GenderUnknown))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelSibling).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), RelSibling).
		WillReturnResult(sqlmock.NewResult(0, 1))

	a := &gedcom.IndividualRecord{Xref: "@I1@", Name: []*gedcom.NameRecord{{Name: "A /One/"}}}
	b := &gedcom.IndividualRecord{Xref: "@I2@", Name: []*gedcom.NameRecord{{Name: "B /Two/"}}}
	fam := &gedcom.FamilyRecord{
		Xref:  "@F1@",
		Child: []*gedcom.IndividualRecord{a, b},
	}
	doc := &gedcom.Gedcom{
		Header:     &gedcom.Header{CharacterSet: "UTF-8", Version: "5.5.1", Form: "LINEAGE-LINKED"},
		Individual: []*gedcom.IndividualRecord{a, b},
		Family:     []*gedcom.FamilyRecord{fam},
	}
	_, err = svc.Import(context.Background(), "t1", encodeDoc(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImportFamilyEvents_skipsWithoutBothParents(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)
	fr := &gedcom.FamilyRecord{
		Event: []*gedcom.EventRecord{{Tag: "MARR", Date: "2000"}},
	}
	n, err := svc.importFamilyEvents(context.Background(), "t1", fr, "", "w1", "now")
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestImportFamilyEvents_marrInsertsTwice(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)

	mock.ExpectExec(qInsertEvent).
		WithArgs(sqlmock.AnyArg(), "h1", "MARR", sqlmock.AnyArg(), "Venue", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertEvent).
		WithArgs(sqlmock.AnyArg(), "w1", "MARR", sqlmock.AnyArg(), "Venue", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	fr := &gedcom.FamilyRecord{
		Event: []*gedcom.EventRecord{{
			Tag: "MARR", Date: "15 JAN 1990", Place: gedcom.PlaceRecord{Name: "Venue"},
		}},
	}
	n, err := svc.importFamilyEvents(context.Background(), "t1", fr, "h1", "w1", "2020-01-01T00:00:00Z")
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestExport_withPeopleSpouseAndMarrEvent(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)

	mock.ExpectQuery(qListPeople).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow("p-a", "Ann", "Zed", GenderFemale, nil, nil, "n1", "").
		AddRow("p-z", "Bob", "Yed", GenderMale, nil, nil, "", ""))

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{
		"id", "source_person_id", "target_person_id", "type",
	}).AddRow("r1", "p-a", "p-z", RelSpouse))

	mock.ExpectQuery(qListEventsByTree).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p-a", "MARR", "2005-06-01T00:00:00Z", "Hall", "", "2020-01-01T00:00:00Z"))

	var buf bytes.Buffer
	if err := svc.Export(context.Background(), "t1", &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	snippet := out
	if len(snippet) > 400 {
		snippet = snippet[:400]
	}
	if !strings.Contains(out, "MARR") || !strings.Contains(out, "F1") {
		t.Fatalf("missing expected tags: %s", snippet)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestExport_parentChildAndTwoMaleSpouses(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	svc := newGedcomService(t, raw)

	mock.ExpectQuery(qListPeople).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow("p1", "Al", "One", GenderMale, nil, nil, "", "").
		AddRow("p2", "Bo", "Two", GenderMale, nil, nil, "", "").
		AddRow("p3", "Cy", "Kid", GenderUnknown, nil, nil, "", ""))

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{
		"id", "source_person_id", "target_person_id", "type",
	}).AddRow("r1", "p1", "p2", RelSpouse).
		AddRow("r2", "p1", "p3", RelFatherChild))

	mock.ExpectQuery(qListEventsByTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "person_id", "event_type", "date_text", "place", "notes", "created_at"}))

	var buf bytes.Buffer
	if err := svc.Export(context.Background(), "t1", &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "FAM") || !strings.Contains(out, "HUSB") {
		t.Fatalf("expected family tags: %.200s", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
