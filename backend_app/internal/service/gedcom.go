package service

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"familytree/backend/internal/db"
	"github.com/google/uuid"
	"github.com/iand/gedcom"
)

// GedcomService imports and exports family trees as GEDCOM.
type GedcomService struct {
	Events        *db.EventRepository
	People        *PersonService
	Relationships *RelationshipService
}

// ImportStats holds counters returned by Import.
type ImportStats struct {
	PeopleCreated       int      `json:"people_created"`
	EventsCreated       int      `json:"events_created"`
	FamilyEventsCreated int      `json:"family_events_created"`
	FamiliesSeen        int      `json:"families_seen"`
	SpouseLinks         int      `json:"spouse_links"`
	ParentLinks         int      `json:"parent_links"`
	SkippedSpouse       int      `json:"skipped_spouse"`
	SkippedParent       int      `json:"skipped_parent"`
	Errors              []string `json:"errors,omitempty"`
}

// Export writes GEDCOM for the tree to w.
func (s *GedcomService) Export(ctx context.Context, treeID string, w io.Writer) error {
	people, err := s.People.List(ctx, treeID)
	if err != nil {
		return err
	}
	sort.Slice(people, func(i, j int) bool { return people[i].ID < people[j].ID })

	rels, err := s.Relationships.ListRelationships(ctx, treeID)
	if err != nil {
		return err
	}

	eventRows, err := s.Events.ListByTree(ctx, treeID)
	if err != nil {
		return err
	}
	eventsByPerson := make(map[string][]db.Event)
	for i := range eventRows {
		r := eventRows[i]
		eventsByPerson[r.PersonID] = append(eventsByPerson[r.PersonID], r)
	}

	xrefToPersonID := make(map[string]string)
	indByID := make(map[string]*gedcom.IndividualRecord)
	peopleByID := make(map[string]db.Person)
	for i := range people {
		p := people[i]
		peopleByID[p.ID] = p
		xref := fmt.Sprintf("I%d", i+1)
		xrefToPersonID[xref] = p.ID
		indByID[p.ID] = buildIndividual(p, xref, eventsByPerson[p.ID])
	}

	coupleFams := make(map[string]*gedcom.FamilyRecord)
	singleFams := make(map[string]*gedcom.FamilyRecord)
	var famList []*gedcom.FamilyRecord
	nextF := 1

	newFam := func() *gedcom.FamilyRecord {
		fr := &gedcom.FamilyRecord{Xref: fmt.Sprintf("F%d", nextF)}
		nextF++
		famList = append(famList, fr)
		return fr
	}

	coupleKey := func(a, b string) string {
		if a < b {
			return a + "\x00" + b
		}
		return b + "\x00" + a
	}

	getOrCreateCoupleFam := func(idA, idB string) *gedcom.FamilyRecord {
		k := coupleKey(idA, idB)
		if fr, ok := coupleFams[k]; ok {
			return fr
		}
		fr := newFam()
		ia, ib := indByID[idA], indByID[idB]
		pa, pb := peopleByID[idA], peopleByID[idB]
		fr.Husband, fr.Wife = assignHusbWife(ia, pa, ib, pb)
		coupleFams[k] = fr
		return fr
	}

	getOrCreateSingleFam := func(parentID string) *gedcom.FamilyRecord {
		if fr, ok := singleFams[parentID]; ok {
			return fr
		}
		fr := newFam()
		ind := indByID[parentID]
		p := peopleByID[parentID]
		switch p.Gender {
		case GenderFemale:
			fr.Wife = ind
		default:
			fr.Husband = ind
		}
		singleFams[parentID] = fr
		return fr
	}

	appendChild := func(fr *gedcom.FamilyRecord, childID string) {
		ch := indByID[childID]
		if ch == nil {
			return
		}
		for _, x := range fr.Child {
			if x == ch {
				return
			}
		}
		fr.Child = append(fr.Child, ch)
	}

	for _, r := range rels {
		if r.Type != RelSpouse {
			continue
		}
		getOrCreateCoupleFam(r.SourcePersonID, r.TargetPersonID)
	}

	parentsByChild := make(map[string][]string)
	for _, r := range rels {
		if !isParentRelType(r.Type) {
			continue
		}
		cid := r.TargetPersonID
		pid := r.SourcePersonID
		parentsByChild[cid] = appendUnique(parentsByChild[cid], pid)
	}

	for childID, par := range parentsByChild {
		sort.Strings(par)
		switch len(par) {
		case 0:
			continue
		case 1:
			fr := getOrCreateSingleFam(par[0])
			appendChild(fr, childID)
		default:
			a, b := par[0], par[1]
			fr := getOrCreateCoupleFam(a, b)
			appendChild(fr, childID)
			for _, extra := range par[2:] {
				fr2 := getOrCreateSingleFam(extra)
				appendChild(fr2, childID)
			}
		}
	}

	// Sibling edges become parentless FAM records (CHIL only).
	seenSiblingFam := make(map[string]bool)
	for _, r := range rels {
		if r.Type != RelSibling {
			continue
		}
		if r.SourcePersonID == "" || r.TargetPersonID == "" || r.SourcePersonID == r.TargetPersonID {
			continue
		}
		a := r.SourcePersonID
		b := r.TargetPersonID
		lo := a
		hi := b
		if hi < lo {
			lo, hi = hi, lo
		}
		k := lo + "\x00" + hi
		if seenSiblingFam[k] {
			continue
		}
		seenSiblingFam[k] = true
		fr := newFam()
		appendChild(fr, lo)
		appendChild(fr, hi)
	}

	for _, fr := range famList {
		flSpouse := &gedcom.FamilyLinkRecord{Family: fr}
		flBirth := &gedcom.FamilyLinkRecord{Family: fr, Type: "birth"}
		if fr.Husband != nil {
			fr.Husband.Family = append(fr.Husband.Family, flSpouse)
		}
		if fr.Wife != nil {
			fr.Wife.Family = append(fr.Wife.Family, flSpouse)
		}
		for _, ch := range fr.Child {
			if ch == nil {
				continue
			}
			ch.Parents = append(ch.Parents, flBirth)
		}
	}

	for _, fr := range famList {
		if fr.Husband == nil || fr.Wife == nil {
			continue
		}
		hid := xrefToPersonID[fr.Husband.Xref]
		wid := xrefToPersonID[fr.Wife.Xref]
		if hid == "" || wid == "" {
			continue
		}
		marr := firstEventOfType(eventsByPerson[hid], eventsByPerson[wid], "MARR")
		div := firstEventOfType(eventsByPerson[hid], eventsByPerson[wid], "DIV")
		if marr != nil {
			fr.Event = append(fr.Event, eventToGedcomEvent(marr))
		}
		if div != nil && (marr == nil || div.ID != marr.ID) {
			fr.Event = append(fr.Event, eventToGedcomEvent(div))
		}
	}

	inds := make([]*gedcom.IndividualRecord, 0, len(indByID))
	for i := range people {
		inds = append(inds, indByID[people[i].ID])
	}

	doc := &gedcom.Gedcom{
		Header: &gedcom.Header{
			SourceSystem: gedcom.SystemRecord{
				Xref:        "FAMILYTREE",
				ProductName: "Family Tree (BAKALAURAS)",
			},
			CharacterSet: "UTF-8",
			Version:      "5.5.1",
			Form:         "LINEAGE-LINKED",
		},
		Source:     nil,
		Individual: inds,
		Family:     famList,
		Trailer:    &gedcom.Trailer{},
	}
	return gedcom.NewEncoder(w).Encode(doc)
}

func firstEventOfType(hRows, wRows []db.Event, typ string) *db.Event {
	for i := range hRows {
		if hRows[i].EventType == typ {
			return &hRows[i]
		}
	}
	for i := range wRows {
		if wRows[i].EventType == typ {
			return &wRows[i]
		}
	}
	return nil
}

func buildIndividual(p db.Person, xref string, evRows []db.Event) *gedcom.IndividualRecord {
	ind := &gedcom.IndividualRecord{Xref: xref}
	g := strings.TrimSpace(p.GivenName)
	f := strings.TrimSpace(p.FamilyName)
	if g != "" || f != "" {
		ind.Name = []*gedcom.NameRecord{{Name: fmt.Sprintf("%s /%s/", g, f)}}
	}
	ind.Sex = genderToSex(p.Gender)

	hasBirt := false
	hasDeat := false
	for i := range evRows {
		switch evRows[i].EventType {
		case "BIRT":
			hasBirt = true
		case "DEAT":
			hasDeat = true
		}
	}

	var evs []*gedcom.EventRecord
	if p.BirthDate.Valid && !hasBirt {
		evs = append(evs, &gedcom.EventRecord{Tag: "BIRT", Date: rfc3339ToGedcomDate(p.BirthDate.String)})
	}
	if p.DeathDate.Valid && !hasDeat {
		evs = append(evs, &gedcom.EventRecord{Tag: "DEAT", Date: rfc3339ToGedcomDate(p.DeathDate.String)})
	}
	for i := range evRows {
		evs = append(evs, eventToGedcomEvent(&evRows[i]))
	}
	ind.Event = evs

	if p.Notes != "" {
		ind.Note = []*gedcom.NoteRecord{{Note: p.Notes}}
	}
	return ind
}

func eventToGedcomEvent(row *db.Event) *gedcom.EventRecord {
	tag, typeQual := gedcomTagForEventType(row.EventType)
	ev := &gedcom.EventRecord{
		Tag:   tag,
		Type:  typeQual,
		Date:  dateTextToGedcomDate(row.DateText),
		Place: gedcom.PlaceRecord{Name: strings.TrimSpace(row.Place)},
	}
	notes := strings.TrimSpace(row.Notes)
	if tag == "EVEN" && typeQual == "" && strings.HasPrefix(notes, "TYPE: ") {
		rest := strings.TrimSpace(strings.TrimPrefix(notes, "TYPE:"))
		if i := strings.Index(rest, "\n"); i >= 0 {
			ev.Type = strings.TrimSpace(rest[:i])
			notes = strings.TrimSpace(rest[i+1:])
		} else {
			ev.Type = rest
			notes = ""
		}
	}
	if notes != "" {
		ev.Note = []*gedcom.NoteRecord{{Note: notes}}
	}
	return ev
}

func gedcomTagForEventType(et string) (tag string, typeQual string) {
	s := strings.TrimSpace(strings.ToUpper(et))
	if s == "" {
		return "EVEN", ""
	}
	if isGedcomLetterTag(s) {
		return s, ""
	}
	return "EVEN", et
}

func dateTextToGedcomDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if t, err := parseFlexibleDate(s); err == nil {
		return rfc3339ToGedcomDate(t.UTC().Format(time.RFC3339))
	}
	return s
}

// Import loads decoded GEDCOM into an empty tree (treeID).
func (s *GedcomService) Import(ctx context.Context, treeID string, data []byte) (ImportStats, error) {
	var st ImportStats
	if err := s.ensureEmptyTree(ctx, treeID); err != nil {
		return st, err
	}
	dec := gedcom.NewDecoder(bytes.NewReader(data))
	doc, err := dec.Decode()
	if err != nil {
		return st, err
	}

	now := time.Now().UTC().Format(time.RFC3339)

	if len(doc.Individual) == 0 {
		return st, nil
	}

	xrefToID := make(map[string]string)
	for _, ind := range doc.Individual {
		if ind == nil || ind.Xref == "" {
			continue
		}
		p := individualToPerson(ind)
		if p.ID == "" {
			p.ID = uuid.New().String()
		}
		if err := s.People.Insert(ctx, treeID, p); err != nil {
			return st, fmt.Errorf("gedcom: add person %s: %w", ind.Xref, err)
		}
		xrefToID[ind.Xref] = p.ID
		st.PeopleCreated++
		if n, err := s.importIndividualEvents(ctx, treeID, p.ID, ind, now); err != nil {
			return st, fmt.Errorf("gedcom: events for %s: %w", ind.Xref, err)
		} else {
			st.EventsCreated += n
		}
	}

	for _, fr := range doc.Family {
		if fr == nil {
			continue
		}
		st.FamiliesSeen++
		hID := xrefOf(fr.Husband, xrefToID)
		wID := xrefOf(fr.Wife, xrefToID)
		if hID != "" && wID != "" {
			if err := s.Relationships.LinkSpouse(ctx, treeID, hID, wID); err != nil {
				st.SkippedSpouse++
				st.Errors = append(st.Errors, fmt.Sprintf("spouse %s+%s: %v", hID, wID, err))
			} else {
				st.SpouseLinks++
			}
		}
		seenChild := make(map[string]bool)
		var childIDs []string
		for _, ch := range fr.Child {
			cid := xrefOf(ch, xrefToID)
			if cid == "" || seenChild[cid] {
				continue
			}
			seenChild[cid] = true
			childIDs = append(childIDs, cid)
			if hID != "" {
				if err := s.linkParentPreferTyped(ctx, treeID, hID, cid, true); err != nil {
					st.SkippedParent++
					st.Errors = append(st.Errors, fmt.Sprintf("father-child %s→%s: %v", hID, cid, err))
				} else {
					st.ParentLinks++
				}
			}
			if wID != "" {
				if err := s.linkParentPreferTyped(ctx, treeID, wID, cid, false); err != nil {
					st.SkippedParent++
					st.Errors = append(st.Errors, fmt.Sprintf("mother-child %s→%s: %v", wID, cid, err))
				} else {
					st.ParentLinks++
				}
			}
		}

		if hID == "" && wID == "" && len(childIDs) >= 2 {
			for i := 0; i < len(childIDs); i++ {
				for j := i + 1; j < len(childIDs); j++ {
					a, b := childIDs[i], childIDs[j]
					if err := s.Relationships.LinkSibling(ctx, treeID, a, b); err != nil {
						st.Errors = append(st.Errors, fmt.Sprintf("siblings %s↔%s: %v", a, b, err))
					}
				}
			}
		}
		if n, err := s.importFamilyEvents(ctx, treeID, fr, hID, wID, now); err != nil {
			st.Errors = append(st.Errors, fmt.Sprintf("family %s events: %v", fr.Xref, err))
		} else {
			st.FamilyEventsCreated += n
		}
	}
	return st, nil
}

func (s *GedcomService) ensureEmptyTree(ctx context.Context, treeID string) error {
	people, err := s.People.List(ctx, treeID)
	if err != nil {
		return err
	}
	if len(people) > 0 {
		return ErrTreeNotEmpty
	}
	rels, err := s.Relationships.ListRelationships(ctx, treeID)
	if err != nil {
		return err
	}
	if len(rels) > 0 {
		return ErrTreeNotEmpty
	}
	return nil
}

func (s *GedcomService) importFamilyEvents(ctx context.Context, treeID string, fr *gedcom.FamilyRecord, hID, wID string, now string) (int, error) {
	if hID == "" || wID == "" {
		return 0, nil
	}
	var n int
	for _, ev := range fr.Event {
		if ev == nil {
			continue
		}
		tag := strings.ToUpper(strings.TrimSpace(ev.Tag))
		if tag != "MARR" && tag != "DIV" {
			continue
		}
		for _, pid := range []string{hID, wID} {
			e := gedcomEventToDB(ev, pid, tag, now)
			if e.EventType == "" {
				continue
			}
			if err := s.Events.Insert(ctx, e); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func (s *GedcomService) importIndividualEvents(ctx context.Context, treeID, personID string, ind *gedcom.IndividualRecord, now string) (int, error) {
	all := individualEventsAll(ind)
	var skipBirt, skipDeat bool
	var n int
	for _, ev := range all {
		if ev == nil {
			continue
		}
		tag := strings.ToUpper(strings.TrimSpace(ev.Tag))
		if tag == "BIRT" && !skipBirt {
			skipBirt = true
			continue
		}
		if tag == "DEAT" && !skipDeat {
			skipDeat = true
			continue
		}
		e := gedcomEventToDB(ev, personID, tag, now)
		if e.EventType == "" {
			continue
		}
		if err := s.Events.Insert(ctx, e); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func gedcomEventToDB(ev *gedcom.EventRecord, personID string, tag string, now string) db.Event {
	tag = strings.ToUpper(strings.TrimSpace(tag))
	if tag == "" {
		tag = strings.ToUpper(strings.TrimSpace(ev.Tag))
	}
	et := tag
	var typeNote string
	if tag == "EVEN" {
		tq := strings.TrimSpace(ev.Type)
		if tq == "" {
			et = "EVEN"
		} else {
			up := strings.ToUpper(tq)
			if len(up) >= 3 && len(up) <= 4 && isGedcomLetterTag(up) {
				et = up
			} else {
				et = "EVEN"
				typeNote = "TYPE: " + tq
			}
		}
	}
	if et == "" {
		return db.Event{}
	}
	notes := strings.TrimSpace(typeNote)
	if len(ev.Note) > 0 && ev.Note[0] != nil {
		n := strings.TrimSpace(ev.Note[0].Note)
		if n != "" {
			if notes != "" {
				notes = notes + "\n\n" + n
			} else {
				notes = n
			}
		}
	}
	notes = appendCitationXrefsToNotes(notes, ev.Citation)
	e := db.Event{
		ID:        uuid.New().String(),
		PersonID:  personID,
		EventType: et,
		DateText:  eventDateToDBString(ev.Date),
		Place:     strings.TrimSpace(ev.Place.Name),
		Notes:     notes,
		CreatedAt: now,
	}
	return e
}

func appendCitationXrefsToNotes(notes string, cites []*gedcom.CitationRecord) string {
	var refs []string
	for _, c := range cites {
		if c == nil || c.Source == nil {
			continue
		}
		x := strings.TrimSpace(c.Source.Xref)
		if x == "" {
			continue
		}
		refs = append(refs, "GEDCOM šaltinio nuoroda: "+x)
	}
	if len(refs) == 0 {
		return notes
	}
	block := strings.Join(refs, "\n")
	if notes != "" {
		return notes + "\n\n" + block
	}
	return block
}

func isGedcomLetterTag(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return len(s) >= 3 && len(s) <= 4
}

func individualEventsAll(ind *gedcom.IndividualRecord) []*gedcom.EventRecord {
	var out []*gedcom.EventRecord
	for _, ev := range ind.Event {
		out = append(out, ev)
	}
	for _, ev := range ind.Attribute {
		out = append(out, ev)
	}
	return out
}

func eventDateToDBString(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if t, err := parseFlexibleDate(s); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	return s
}

func xrefOf(ind *gedcom.IndividualRecord, m map[string]string) string {
	if ind == nil {
		return ""
	}
	return m[ind.Xref]
}

// HUSB/WIFE slot and parent gender pick mother/father vs generic parent link when possible.
func (s *GedcomService) linkParentPreferTyped(ctx context.Context, treeID, parentID, childID string, slotMale bool) error {
	p, err := s.People.Get(ctx, treeID, parentID)
	if err != nil {
		return err
	}
	if slotMale {
		if p.Gender == GenderMale {
			if err := s.Relationships.LinkFatherChild(ctx, treeID, parentID, childID); err == nil {
				return nil
			}
		} else if p.Gender == GenderFemale {
			if err := s.Relationships.LinkMotherChild(ctx, treeID, parentID, childID); err == nil {
				return nil
			}
		}
	} else {
		if p.Gender == GenderFemale {
			if err := s.Relationships.LinkMotherChild(ctx, treeID, parentID, childID); err == nil {
				return nil
			}
		} else if p.Gender == GenderMale {
			if err := s.Relationships.LinkFatherChild(ctx, treeID, parentID, childID); err == nil {
				return nil
			}
		}
	}
	return s.Relationships.LinkParentChild(ctx, treeID, parentID, childID)
}

func individualToPerson(ind *gedcom.IndividualRecord) db.Person {
	p := db.Person{Gender: GenderUnknown}
	var given, family string
	if len(ind.Name) > 0 && ind.Name[0] != nil {
		pn := gedcom.SplitPersonalName(ind.Name[0].Name)
		given = strings.TrimSpace(pn.Given)
		family = strings.TrimSpace(pn.Surname)
	}
	p.GivenName = given
	p.FamilyName = family

	switch strings.ToUpper(strings.TrimSpace(ind.Sex)) {
	case "M":
		p.Gender = GenderMale
	case "F":
		p.Gender = GenderFemale
	default:
		p.Gender = GenderUnknown
	}

	for _, ev := range individualEventsAll(ind) {
		if ev == nil {
			continue
		}
		switch strings.ToUpper(strings.TrimSpace(ev.Tag)) {
		case "BIRT":
			if !p.BirthDate.Valid {
				bd := gedcomDateToNull(ev.Date)
				if bd.Valid {
					p.BirthDate = bd
				}
			}
		case "DEAT":
			if !p.DeathDate.Valid {
				dd := gedcomDateToNull(ev.Date)
				if dd.Valid {
					p.DeathDate = dd
				}
			}
		}
	}

	var noteParts []string
	for _, n := range ind.Note {
		if n != nil && strings.TrimSpace(n.Note) != "" {
			noteParts = append(noteParts, strings.TrimSpace(n.Note))
		}
	}
	p.Notes = strings.Join(noteParts, "\n\n")
	return p
}

func gedcomDateToNull(s string) sql.NullString {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullString{}
	}
	t, err := parseFlexibleDate(s)
	if err != nil {
		return sql.NullString{}
	}
	return sql.NullString{String: t.UTC().Format(time.RFC3339), Valid: true}
}

var gedcomMonthReplacer = strings.NewReplacer(
	"JAN", "Jan", "FEB", "Feb", "MAR", "Mar", "APR", "Apr",
	"MAY", "May", "JUN", "Jun", "JUL", "Jul", "AUG", "Aug",
	"SEP", "Sep", "OCT", "Oct", "NOV", "Nov", "DEC", "Dec",
)

func normalizeGedcomDate(s string) string {
	parts := strings.Fields(s)
	if len(parts) != 3 {
		return s
	}
	parts[1] = gedcomMonthReplacer.Replace(strings.ToUpper(parts[1]))
	return strings.Join(parts, " ")
}

func parseFlexibleDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	layouts := []string{
		"2 Jan 2006",
		"02 Jan 2006",
		"2006-01-02",
		"2006-01",
		time.RFC3339,
		time.RFC3339Nano,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	norm := normalizeGedcomDate(s)
	for _, layout := range []string{"2 Jan 2006", "02 Jan 2006"} {
		if t, err := time.Parse(layout, norm); err == nil {
			return t, nil
		}
	}
	parts := strings.Fields(s)
	if len(parts) == 1 {
		if y, err := strconv.Atoi(parts[0]); err == nil && y >= 1000 && y <= 3000 {
			return time.Date(y, 1, 1, 12, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("unparsed date %q", s)
}

func rfc3339ToGedcomDate(s string) string {
	var t time.Time
	var err error
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		t, err = time.Parse(layout, s)
		if err == nil {
			break
		}
	}
	if err != nil {
		return strings.TrimSpace(s)
	}
	months := []string{"", "JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	return fmt.Sprintf("%d %s %d", t.Day(), months[int(t.Month())], t.Year())
}

func genderToSex(g int) string {
	switch g {
	case GenderMale:
		return "M"
	case GenderFemale:
		return "F"
	default:
		return "U"
	}
}

func assignHusbWife(ia *gedcom.IndividualRecord, pa db.Person, ib *gedcom.IndividualRecord, pb db.Person) (*gedcom.IndividualRecord, *gedcom.IndividualRecord) {
	switch {
	case pa.Gender == GenderMale && pb.Gender != GenderMale:
		return ia, ib
	case pb.Gender == GenderMale && pa.Gender != GenderMale:
		return ib, ia
	case pa.Gender == GenderFemale && pb.Gender != GenderFemale:
		return ib, ia
	case pb.Gender == GenderFemale && pa.Gender != GenderFemale:
		return ia, ib
	default:
		if ia.Xref < ib.Xref {
			return ia, ib
		}
		return ib, ia
	}
}

func isParentRelType(t int) bool {
	return t == RelParentChild || t == RelMotherChild || t == RelFatherChild
}

func appendUnique(xs []string, v string) []string {
	for _, x := range xs {
		if x == v {
			return xs
		}
	}
	return append(xs, v)
}
