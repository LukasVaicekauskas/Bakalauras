package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"familytree/backend/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	qGetPerson = `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE id = $1 AND tree_id = $2 LIMIT 1`

	qListPeople = `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE tree_id = $1
ORDER BY family_name, given_name`

	qListRelationships = `
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`

	qCreatePerson = `
INSERT INTO people (tree_id, id, given_name, family_name, gender, birth_date, death_date, notes, photo_path)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	qUpdatePerson = `
UPDATE people
SET given_name = $1, family_name = $2, gender = $3, birth_date = $4, death_date = $5, notes = $6, photo_path = $7
WHERE id = $8 AND tree_id = $9`

	qDeletePerson = `DELETE FROM people WHERE id = $1 AND tree_id = $2`

	qInsertRelationship = `INSERT INTO relationships (id, source_person_id, target_person_id, type) VALUES ($1, $2, $3, $4)`

	qDeleteRelationship = `
DELETE FROM relationships r
WHERE r.id = $1
  AND EXISTS (SELECT 1 FROM people p WHERE p.id = r.source_person_id AND p.tree_id = $2)
  AND EXISTS (SELECT 1 FROM people p2 WHERE p2.id = r.target_person_id AND p2.tree_id = $2)`
)

func nullStr(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func personRow(id, given, fam string, gender int, bd, dd sql.NullString, notes, photo string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow(id, given, fam, gender, bd, dd, notes, photo)
}

func newRelationships(t *testing.T) (*RelationshipService, *sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	g := &RelationshipService{Relationships: store.Relationships, People: store.People}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return g, raw, mock, done
}

func TestLinkSpouse_success(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()

	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), "a", "b", RelSpouse).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), "b", "a", RelSpouse).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.LinkSpouse(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkSpouse_self(t *testing.T) {
	g, _, _, done := newRelationships(t)
	defer done()
	if err := g.LinkSpouse(context.Background(), "t1", "x", "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSpouse_missingPerson(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnError(sql.ErrNoRows)
	if err := g.LinkSpouse(context.Background(), "t1", "a", "b"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSibling_success(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), "a", "b", RelSibling).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), "b", "a", RelSibling).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.LinkSibling(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkSibling_marriedPair(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "a", "b", RelSpouse),
	)
	if err := g.LinkSibling(context.Background(), "t1", "a", "b"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkParentChild_success(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 1, nullStr("1970-01-01T00:00:00Z"), sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, nullStr("2000-01-01T00:00:00Z"), sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertRelationship).
		WithArgs(sqlmock.AnyArg(), "p", "c", RelParentChild).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.LinkParentChild(context.Background(), "t1", "p", "c"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkParentChild_cycle(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkParentChild(context.Background(), "t1", "c", "p"); err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestLinkMotherChild_rejectsMaleMarkedMother(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("m", "t1").WillReturnRows(personRow("m", "M", "", GenderMale, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkMotherChild(context.Background(), "t1", "m", "c"); err == nil {
		t.Fatal("expected gender error")
	}
}

func TestPersonContext_emptyGraph(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	for i := 0; i < 6; i++ {
		mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
			sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
		)
	}
	ctx, err := g.PersonContext(context.Background(), "t1", "p")
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Parents) != 0 || len(ctx.Children) != 0 || len(ctx.Spouses) != 0 || len(ctx.Siblings) != 0 {
		t.Fatalf("%+v", ctx)
	}
	if ctx.Mother != nil || ctx.Father != nil {
		t.Fatalf("mother=%v father=%v", ctx.Mother, ctx.Father)
	}
}

func TestGetParents_and_GetChildren(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p1", "c", RelParentChild).
			AddRow("r2", "p2", "c", RelParentChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "P1", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("p2", "t1").WillReturnRows(personRow("p2", "P2", "", 0, sql.NullString{}, sql.NullString{}, "", ""))

	ps, err := g.GetParents(context.Background(), "t1", "c")
	if err != nil || len(ps) != 2 {
		t.Fatalf("parents %+v err %v", ps, err)
	}

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c1", RelParentChild).
			AddRow("r2", "p", "c2", RelParentChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("c1", "t1").WillReturnRows(personRow("c1", "C1", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c2", "t1").WillReturnRows(personRow("c2", "C2", "", 0, sql.NullString{}, sql.NullString{}, "", ""))

	ch, err := g.GetChildren(context.Background(), "t1", "p")
	if err != nil || len(ch) != 2 {
		t.Fatalf("children %+v err %v", ch, err)
	}
}

func TestGetMother_GetFather(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "m", "c", RelMotherChild).
			AddRow("r2", "f", "c", RelFatherChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("m", "t1").WillReturnRows(personRow("m", "Mom", "", GenderFemale, sql.NullString{}, sql.NullString{}, "", ""))
	m, err := g.GetMother(context.Background(), "t1", "c")
	if err != nil || m == nil || m.ID != "m" {
		t.Fatalf("mother %+v %v", m, err)
	}

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r2", "f", "c", RelFatherChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("f", "t1").WillReturnRows(personRow("f", "Dad", "", GenderMale, sql.NullString{}, sql.NullString{}, "", ""))
	f, err := g.GetFather(context.Background(), "t1", "c")
	if err != nil || f == nil || f.ID != "f" {
		t.Fatalf("father %+v %v", f, err)
	}
}

func TestGetAncestors(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "gp", "p", RelParentChild).
			AddRow("r2", "p", "c", RelParentChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("gp", "t1").WillReturnRows(personRow("gp", "GP", "", 0, sql.NullString{}, sql.NullString{}, "", ""))

	anc, err := g.GetAncestors(context.Background(), "t1", "c", 5)
	if err != nil || len(anc) != 2 {
		t.Fatalf("ancestors %+v %v", anc, err)
	}
}

func TestUnlinkSpouse(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "a", "b", RelSpouse).
			AddRow("r2", "b", "a", RelSpouse),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("r1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qDeleteRelationship).WithArgs("r2", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UnlinkSpouse(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestUnlinkParentChild(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("r1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UnlinkParentChild(context.Background(), "t1", "p", "c"); err != nil {
		t.Fatal(err)
	}
}

func TestParseTime_and_getAgeYearsAt(t *testing.T) {
	if _, err := parseTime("not-a-date"); err == nil {
		t.Fatal("expected parse error")
	}
	t1990, err := parseTime("1990-01-15T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	t2010, err := parseTime("2010-06-01T12:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if getAgeYearsAt(t1990, t2010) < 18 {
		t.Fatal("age should be >= 18")
	}
	tBirthMidYear := time.Date(1990, 6, 15, 0, 0, 0, 0, time.UTC)
	tDayBeforeBirthday := time.Date(2009, 6, 10, 0, 0, 0, 0, time.UTC)
	if getAgeYearsAt(tBirthMidYear, tDayBeforeBirthday) != 18 {
		t.Fatalf("want 18 got %d", getAgeYearsAt(tBirthMidYear, tDayBeforeBirthday))
	}
}

func TestLinkParentChild_parentTooYoung(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(
		personRow("p", "P", "", 1, nullStr("2010-01-01T00:00:00Z"), sql.NullString{}, "", ""),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(
		personRow("c", "C", "", 0, nullStr("2015-01-01T00:00:00Z"), sql.NullString{}, "", ""),
	)
	if err := g.LinkParentChild(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected min parent age error")
	}
}

func TestListRelationships_nonNilEmpty(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	rels, err := g.ListRelationships(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if rels == nil {
		t.Fatal("want non-nil empty slice")
	}
}

func TestGetSpouses_and_GetSiblings(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "a", "b", RelSpouse),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	sp, err := g.GetSpouses(context.Background(), "t1", "a")
	if err != nil || len(sp) != 1 || sp[0].ID != "b" {
		t.Fatalf("spouses %+v %v", sp, err)
	}

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("s1", "a", "c", RelSibling),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	sb, err := g.GetSiblings(context.Background(), "t1", "a")
	if err != nil || len(sb) != 1 || sb[0].ID != "c" {
		t.Fatalf("siblings %+v %v", sb, err)
	}
}

func TestUnlinkSibling(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("s1", "a", "b", RelSibling).
			AddRow("s2", "b", "a", RelSibling),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("s1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qDeleteRelationship).WithArgs("s2", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UnlinkSibling(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestUnlinkMotherChild_and_UnlinkFatherChild(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("m1", "mom", "c", RelMotherChild),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("m1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UnlinkMotherChild(context.Background(), "t1", "mom", "c"); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("f1", "dad", "c", RelFatherChild),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("f1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UnlinkFatherChild(context.Background(), "t1", "dad", "c"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkFatherChild_rejectsFemaleMarkedFather(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("f", "t1").WillReturnRows(personRow("f", "F", "", GenderFemale, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkFatherChild(context.Background(), "t1", "f", "c"); err == nil {
		t.Fatal("expected gender error")
	}
}

func TestGetFather_missingPersonRow(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("f1", "gone", "c", RelFatherChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("gone", "t1").WillReturnError(sql.ErrNoRows)
	f, err := g.GetFather(context.Background(), "t1", "c")
	if err != nil || f != nil {
		t.Fatalf("father %+v err %v", f, err)
	}
}

func TestGetMother_missingPersonRow(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("m1", "gone", "c", RelMotherChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("gone", "t1").WillReturnError(sql.ErrNoRows)
	m, err := g.GetMother(context.Background(), "t1", "c")
	if err != nil || m != nil {
		t.Fatalf("mother %+v err %v", m, err)
	}
}

func TestLinkSpouse_replacesOtherSpouse(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("old", "x", "a", RelSpouse),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("old", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertRelationship).WithArgs(sqlmock.AnyArg(), "a", "b", RelSpouse).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).WithArgs(sqlmock.AnyArg(), "b", "a", RelSpouse).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.LinkSpouse(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkSpouse_siblingsCannotMarry(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("s1", "a", "b", RelSibling),
	)
	if err := g.LinkSpouse(context.Background(), "t1", "a", "b"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSpouse_ancestorCannotMarry(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	if err := g.LinkSpouse(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSpouse_alreadyLinked_noExtraInsert(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	spouseRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "a", "b", RelSpouse).
			AddRow("r2", "b", "a", RelSpouse)
	}
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(spouseRows())
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(spouseRows())
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkSpouse(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkMotherChild_replacesExistingMother(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("old", "m0", "c", RelMotherChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("m1", "t1").WillReturnRows(personRow("m1", "M1", "", GenderFemale, nullStr("1980-01-01T00:00:00Z"), sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, nullStr("2005-01-01T00:00:00Z"), sql.NullString{}, "", ""))
	mock.ExpectExec(qDeleteRelationship).WithArgs("old", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).WithArgs(sqlmock.AnyArg(), "m1", "c", RelMotherChild).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.LinkMotherChild(context.Background(), "t1", "m1", "c"); err != nil {
		t.Fatal(err)
	}
}

func TestGetAncestors_defaultMaxGenerations(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	anc, err := g.GetAncestors(context.Background(), "t1", "c", 0)
	if err != nil || len(anc) != 1 {
		t.Fatalf("ancestors %+v %v", anc, err)
	}
}

func TestUnlinkParentChild_deleteFails(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	mock.ExpectExec(qDeleteRelationship).WithArgs("r1", "t1").WillReturnError(errors.New("db boom"))
	if err := g.UnlinkParentChild(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkParentChild_spouseCannotBeParent(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("s1", "p", "c", RelSpouse),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkParentChild(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkParentChild_parentDiedBeforeChildBirth(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(
		personRow("p", "P", "", 0, nullStr("1950-01-01T00:00:00Z"), nullStr("1990-01-01T00:00:00Z"), "", ""),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(
		personRow("c", "C", "", 0, nullStr("2000-01-01T00:00:00Z"), sql.NullString{}, "", ""),
	)
	if err := g.LinkParentChild(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSibling_duplicateForwardEdges_prunesExtra(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("s1", "a", "b", RelSibling).
			AddRow("s2", "a", "b", RelSibling),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("a", "t1").WillReturnRows(personRow("a", "A", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("b", "t1").WillReturnRows(personRow("b", "B", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qDeleteRelationship).WithArgs("s2", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationship).WithArgs(sqlmock.AnyArg(), "b", "a", RelSibling).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.LinkSibling(context.Background(), "t1", "a", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestLinkParentChild_siblingCannotBeParent(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("si", "p", "c", RelSibling),
	)
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	if err := g.LinkParentChild(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLinkSibling_ancestorBlocked(t *testing.T) {
	g, _, mock, done := newRelationships(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p", "t1").WillReturnRows(personRow("p", "P", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qGetPerson).WithArgs("c", "t1").WillReturnRows(personRow("c", "C", "", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListRelationships).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "p", "c", RelParentChild),
	)
	if err := g.LinkSibling(context.Background(), "t1", "p", "c"); err == nil {
		t.Fatal("expected error")
	}
}
