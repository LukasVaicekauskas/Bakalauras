package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
)

type RelationshipService struct {
	Relationships *db.RelationshipRepository
	People        *db.PersonRepository
}

func (g *RelationshipService) ListRelationships(ctx context.Context, treeID string) ([]db.Relationship, error) {
	return g.Relationships.List(ctx, treeID)
}

func (g *RelationshipService) LinkSpouse(ctx context.Context, treeID string, personID, spouseID string) error {
	return g.linkSpouseInternal(ctx, treeID, personID, spouseID)
}

func (g *RelationshipService) UnlinkSpouse(ctx context.Context, treeID string, personID, spouseID string) error {
	return g.unlinkSymmetric(ctx, treeID, RelSpouse, personID, spouseID)
}

func (g *RelationshipService) GetSpouses(ctx context.Context, treeID string, personID string) ([]db.Person, error) {
	return g.getRelatedPeople(ctx, treeID, RelSpouse, personID)
}

func (g *RelationshipService) LinkSibling(ctx context.Context, treeID string, personID, siblingID string) error {
	if personID == siblingID {
		return errors.New(usermsg.CannotLinkToSelf)
	}
	if _, err := g.requirePerson(ctx, treeID, personID); err != nil {
		return err
	}
	if _, err := g.requirePerson(ctx, treeID, siblingID); err != nil {
		return err
	}
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	if hasSymmetricLink(rels, RelSpouse, personID, siblingID) {
		return errors.New(usermsg.SiblingsCantBeMarried)
	}
	if isAncestorOf(personID, siblingID, rels) || isAncestorOf(siblingID, personID, rels) {
		return errors.New(usermsg.AncestorDescendantAsSibling)
	}
	if isAuntUncleNieceNephew(personID, siblingID, rels) {
		return errors.New(usermsg.AuntUncleSiblingConflict)
	}
	// If we can detect a shared ancestor but not a shared parent, they're cousins/other relatives,
	// not siblings. (If parents are unknown, we allow sibling links.)
	if haveCommonAncestorWithinDepth(personID, siblingID, rels, 4) && !shareAParent(personID, siblingID, rels) {
		return errors.New(usermsg.CousinsCantBeSiblings)
	}
	return g.linkSymmetric(ctx, treeID, RelSibling, personID, siblingID, rels)
}

func (g *RelationshipService) UnlinkSibling(ctx context.Context, treeID string, personID, siblingID string) error {
	return g.unlinkSymmetric(ctx, treeID, RelSibling, personID, siblingID)
}

func (g *RelationshipService) GetSiblings(ctx context.Context, treeID string, personID string) ([]db.Person, error) {
	return g.getRelatedPeople(ctx, treeID, RelSibling, personID)
}

func (g *RelationshipService) LinkParentChild(ctx context.Context, treeID string, parentID, childID string) error {
	return g.linkParentChildInternal(ctx, treeID, RelParentChild, parentID, childID, false)
}

func (g *RelationshipService) LinkMotherChild(ctx context.Context, treeID string, motherID, childID string) error {
	return g.linkParentChildInternal(ctx, treeID, RelMotherChild, motherID, childID, true)
}

func (g *RelationshipService) LinkFatherChild(ctx context.Context, treeID string, fatherID, childID string) error {
	return g.linkParentChildInternal(ctx, treeID, RelFatherChild, fatherID, childID, true)
}

func (g *RelationshipService) UnlinkParentChild(ctx context.Context, treeID string, parentID, childID string) error {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	for _, r := range rels {
		if r.Type == RelParentChild && r.SourcePersonID == parentID && r.TargetPersonID == childID {
			if err := g.Relationships.Delete(ctx, treeID, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *RelationshipService) UnlinkMotherChild(ctx context.Context, treeID string, motherID, childID string) error {
	return g.unlinkTyped(ctx, treeID, RelMotherChild, motherID, childID)
}

func (g *RelationshipService) UnlinkFatherChild(ctx context.Context, treeID string, fatherID, childID string) error {
	return g.unlinkTyped(ctx, treeID, RelFatherChild, fatherID, childID)
}

func (g *RelationshipService) GetMother(ctx context.Context, treeID string, personID string) (*db.Person, error) {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	for _, r := range rels {
		if r.Type == RelMotherChild && r.TargetPersonID == personID {
			p, err := g.People.Get(ctx, treeID, r.SourcePersonID)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}
			return &p, err
		}
	}
	return nil, nil
}

func (g *RelationshipService) GetFather(ctx context.Context, treeID string, personID string) (*db.Person, error) {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	for _, r := range rels {
		if r.Type == RelFatherChild && r.TargetPersonID == personID {
			p, err := g.People.Get(ctx, treeID, r.SourcePersonID)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}
			return &p, err
		}
	}
	return nil, nil
}

func (g *RelationshipService) GetParents(ctx context.Context, treeID string, personID string) ([]db.Person, error) {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var ids []string
	for _, r := range rels {
		if isParentType(r.Type) && r.TargetPersonID == personID {
			if !seen[r.SourcePersonID] {
				seen[r.SourcePersonID] = true
				ids = append(ids, r.SourcePersonID)
			}
		}
	}
	var out []db.Person
	for _, id := range ids {
		p, err := g.People.Get(ctx, treeID, id)
		if err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func (g *RelationshipService) GetChildren(ctx context.Context, treeID string, personID string) ([]db.Person, error) {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var ids []string
	for _, r := range rels {
		if isParentType(r.Type) && r.SourcePersonID == personID {
			if !seen[r.TargetPersonID] {
				seen[r.TargetPersonID] = true
				ids = append(ids, r.TargetPersonID)
			}
		}
	}
	var out []db.Person
	for _, id := range ids {
		p, err := g.People.Get(ctx, treeID, id)
		if err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func (g *RelationshipService) GetAncestors(ctx context.Context, treeID string, personID string, maxGenerations int) ([]db.Person, error) {
	if maxGenerations <= 0 {
		maxGenerations = 10
	}
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	var parentRels []db.Relationship
	for _, r := range rels {
		if isParentType(r.Type) {
			parentRels = append(parentRels, r)
		}
	}
	parentsByChild := make(map[string][]string)
	for _, r := range parentRels {
		parentsByChild[r.TargetPersonID] = append(parentsByChild[r.TargetPersonID], r.SourcePersonID)
	}
	q := []string{personID}
	seen := map[string]bool{personID: true}
	var result []db.Person
	gen := 0
	for len(q) > 0 && gen < maxGenerations {
		n := len(q)
		for i := 0; i < n; i++ {
			cur := q[0]
			q = q[1:]
			for _, pid := range parentsByChild[cur] {
				if seen[pid] {
					continue
				}
				seen[pid] = true
				p, err := g.People.Get(ctx, treeID, pid)
				if err == nil {
					result = append(result, p)
					q = append(q, pid)
				}
			}
		}
		gen++
	}
	return result, nil
}

// PersonRelationshipContext is the family graph around one person.
type PersonRelationshipContext struct {
	Parents  []db.Person
	Children []db.Person
	Spouses  []db.Person
	Siblings []db.Person
	Mother   *db.Person
	Father   *db.Person
}

func (s *RelationshipService) PersonContext(ctx context.Context, treeID, personID string) (PersonRelationshipContext, error) {
	var out PersonRelationshipContext
	var err error
	out.Parents, err = s.GetParents(ctx, treeID, personID)
	if err != nil {
		return out, err
	}
	out.Children, err = s.GetChildren(ctx, treeID, personID)
	if err != nil {
		return out, err
	}
	out.Spouses, err = s.GetSpouses(ctx, treeID, personID)
	if err != nil {
		return out, err
	}
	out.Siblings, err = s.GetSiblings(ctx, treeID, personID)
	if err != nil {
		return out, err
	}
	out.Mother, err = s.GetMother(ctx, treeID, personID)
	if err != nil {
		return out, err
	}
	out.Father, err = s.GetFather(ctx, treeID, personID)
	return out, err
}

func (g *RelationshipService) requirePerson(ctx context.Context, treeID, id string) (db.Person, error) {
	p, err := g.People.Get(ctx, treeID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Person{}, errors.New(usermsg.PersonDoesNotExist)
	}
	return p, err
}

func (g *RelationshipService) linkSpouseInternal(ctx context.Context, treeID string, personAID, personBID string) error {
	if personAID == personBID {
		return errors.New(usermsg.CannotLinkToSelf)
	}
	if _, err := g.requirePerson(ctx, treeID, personAID); err != nil {
		return err
	}
	if _, err := g.requirePerson(ctx, treeID, personBID); err != nil {
		return err
	}
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	if hasSymmetricLink(rels, RelSibling, personAID, personBID) || shareAParent(personAID, personBID, rels) {
		return errors.New(usermsg.SiblingsCantBeMarried)
	}
	if isAncestorOf(personAID, personBID, rels) || isAncestorOf(personBID, personAID, rels) {
		return errors.New(usermsg.CannotMarryAncestor)
	}
	if isAuntUncleNieceNephew(personAID, personBID, rels) {
		return errors.New(usermsg.CannotMarryAuntUncle)
	}
	// Disallow cousin marriages. We treat 1st–3rd cousins as a shared ancestor within 4 generations
	// (parents, grandparents, great-grandparents, great-great-grandparents). Siblings/ancestor links are checked above.
	if haveCommonAncestorWithinDepth(personAID, personBID, rels, 4) {
		return errors.New(usermsg.CousinsCantMarry)
	}
	for _, r := range rels {
		if r.Type != RelSpouse {
			continue
		}
		touchesA := r.SourcePersonID == personAID || r.TargetPersonID == personAID
		touchesB := r.SourcePersonID == personBID || r.TargetPersonID == personBID
		if !touchesA && !touchesB {
			continue
		}
		isAB := (r.SourcePersonID == personAID && r.TargetPersonID == personBID) ||
			(r.SourcePersonID == personBID && r.TargetPersonID == personAID)
		if !isAB {
			if err := g.Relationships.Delete(ctx, treeID, r.ID); err != nil {
				return err
			}
		}
	}
	rels, err = g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	return g.linkSymmetric(ctx, treeID, RelSpouse, personAID, personBID, rels)
}

func (g *RelationshipService) linkSymmetric(ctx context.Context, treeID string, typ int, personAID, personBID string, rels []db.Relationship) error {
	if personAID == personBID {
		return errors.New(usermsg.CannotLinkToSelf)
	}
	if _, err := g.requirePerson(ctx, treeID, personAID); err != nil {
		return err
	}
	if _, err := g.requirePerson(ctx, treeID, personBID); err != nil {
		return err
	}
	if rels == nil {
		var err error
		rels, err = g.Relationships.List(ctx, treeID)
		if err != nil {
			return err
		}
	}
	var forward, reverse []db.Relationship
	for _, r := range rels {
		if r.Type != typ {
			continue
		}
		if r.SourcePersonID == personAID && r.TargetPersonID == personBID {
			forward = append(forward, r)
		}
		if r.SourcePersonID == personBID && r.TargetPersonID == personAID {
			reverse = append(reverse, r)
		}
	}
	for i := 1; i < len(forward); i++ {
		if err := g.Relationships.Delete(ctx, treeID, forward[i].ID); err != nil {
			return err
		}
	}
	for i := 1; i < len(reverse); i++ {
		if err := g.Relationships.Delete(ctx, treeID, reverse[i].ID); err != nil {
			return err
		}
	}
	if len(forward) == 0 {
		r := db.Relationship{ID: uuid.New().String(), SourcePersonID: personAID, TargetPersonID: personBID, Type: typ}
		if err := g.Relationships.Insert(ctx, r); err != nil {
			return err
		}
	}
	if len(reverse) == 0 {
		r := db.Relationship{ID: uuid.New().String(), SourcePersonID: personBID, TargetPersonID: personAID, Type: typ}
		if err := g.Relationships.Insert(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

func (g *RelationshipService) unlinkSymmetric(ctx context.Context, treeID string, typ int, personAID, personBID string) error {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	for _, r := range rels {
		if r.Type != typ {
			continue
		}
		if (r.SourcePersonID == personAID && r.TargetPersonID == personBID) ||
			(r.SourcePersonID == personBID && r.TargetPersonID == personAID) {
			if err := g.Relationships.Delete(ctx, treeID, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *RelationshipService) unlinkTyped(ctx context.Context, treeID string, typ int, parentID, childID string) error {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	for _, r := range rels {
		if r.Type == typ && r.SourcePersonID == parentID && r.TargetPersonID == childID {
			if err := g.Relationships.Delete(ctx, treeID, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *RelationshipService) getRelatedPeople(ctx context.Context, treeID string, typ int, personID string) ([]db.Person, error) {
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var ids []string
	for _, r := range rels {
		if r.Type != typ {
			continue
		}
		if r.SourcePersonID != personID && r.TargetPersonID != personID {
			continue
		}
		other := r.SourcePersonID
		if r.SourcePersonID == personID {
			other = r.TargetPersonID
		}
		if !seen[other] {
			seen[other] = true
			ids = append(ids, other)
		}
	}
	var out []db.Person
	for _, id := range ids {
		p, err := g.People.Get(ctx, treeID, id)
		if err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func (g *RelationshipService) linkParentChildInternal(ctx context.Context, treeID string, typ int, parentID, childID string, enforceSingle bool) error {
	if parentID == childID {
		return errors.New(usermsg.CannotSetSelfAsParent)
	}
	rels, err := g.Relationships.List(ctx, treeID)
	if err != nil {
		return err
	}
	parent, err := g.People.Get(ctx, treeID, parentID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New(usermsg.ParentDoesNotExist)
	}
	if err != nil {
		return err
	}
	child, err := g.People.Get(ctx, treeID, childID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New(usermsg.ChildDoesNotExist)
	}
	if err != nil {
		return err
	}
	if err := g.validateParentChildLink(ctx, typ, parentID, childID, parent, child, rels); err != nil {
		return err
	}
	anc := getAncestorsTransitive(parentID, rels, 100)
	if anc[childID] {
		return errors.New(usermsg.CannotCreateCycle)
	}
	if enforceSingle {
		var existing []db.Relationship
		for _, r := range rels {
			if r.Type == typ && r.TargetPersonID == childID {
				existing = append(existing, r)
			}
		}
		var keep *db.Relationship
		for i := range existing {
			if existing[i].SourcePersonID == parentID {
				keep = &existing[i]
				break
			}
		}
		for _, r := range existing {
			if keep == nil || r.ID != keep.ID {
				if err := g.Relationships.Delete(ctx, treeID, r.ID); err != nil {
					return err
				}
			}
		}
		if keep != nil {
			return nil
		}
	} else {
		for _, r := range rels {
			if r.Type == typ && r.SourcePersonID == parentID && r.TargetPersonID == childID {
				return nil
			}
		}
	}
	r := db.Relationship{ID: uuid.New().String(), SourcePersonID: parentID, TargetPersonID: childID, Type: typ}
	return g.Relationships.Insert(ctx, r)
}

func (g *RelationshipService) validateParentChildLink(_ context.Context, typ int, parentID, childID string, parent, child db.Person, rels []db.Relationship) error {
	if hasSymmetricLink(rels, RelSpouse, parentID, childID) {
		return errors.New(usermsg.SpouseCannotBeParentChild)
	}
	if hasSymmetricLink(rels, RelSibling, parentID, childID) || shareAParent(parentID, childID, rels) {
		return errors.New(usermsg.SiblingCannotBeParentChild)
	}
	// Two siblings cannot be set as parents of the same child.
	for existingParentID := range getParentIDs(childID, rels) {
		if existingParentID == "" || existingParentID == parentID {
			continue
		}
		if isSiblingLike(parentID, existingParentID, rels) {
			return errors.New(usermsg.ParentsCannotBeSiblings)
		}
	}
	// Prevent cycles and nonsensical generation collapses.
	// - Child cannot become ancestor of parent (cycle)
	// - Existing ancestor/descendant relationships cannot be re-labeled as direct parent/child
	if isAncestorOf(childID, parentID, rels) {
		return errors.New(usermsg.DescendantCannotBeParent)
	}
	if isAncestorOf(parentID, childID, rels) {
		return errors.New(usermsg.AncestorCannotBeDirectParent)
	}
	// Block cases like: trying to set "you" as parent of "your father's/grandfather's spouse".
	// (i.e., the child is a spouse of some ancestor of the parent)
	if isSpouseOfAnyAncestor(parentID, childID, rels) {
		return errors.New(usermsg.ParentChildLinkToAncestorSpouse)
	}
	var spousesOfChild []string
	for _, r := range rels {
		if r.Type != RelSpouse {
			continue
		}
		if r.SourcePersonID == childID {
			spousesOfChild = append(spousesOfChild, r.TargetPersonID)
		} else if r.TargetPersonID == childID {
			spousesOfChild = append(spousesOfChild, r.SourcePersonID)
		}
	}
	if len(spousesOfChild) > 0 {
		newParents := getParentIDs(childID, rels)
		newParents[parentID] = struct{}{}
		for _, spouseID := range spousesOfChild {
			spParents := getParentIDs(spouseID, rels)
			for p := range newParents {
				if _, ok := spParents[p]; ok {
					return errors.New(usermsg.SpousesBecomeSiblings)
				}
			}
		}
	}
	if typ == RelMotherChild {
		var fatherID string
		for _, r := range rels {
			if r.Type == RelFatherChild && r.TargetPersonID == childID {
				fatherID = r.SourcePersonID
				break
			}
		}
		if fatherID != "" && fatherID == parentID {
			return errors.New(usermsg.MotherFatherSamePerson)
		}
		if parent.Gender == GenderMale {
			return errors.New(usermsg.MotherMarkedMale)
		}
	} else if typ == RelFatherChild {
		var motherID string
		for _, r := range rels {
			if r.Type == RelMotherChild && r.TargetPersonID == childID {
				motherID = r.SourcePersonID
				break
			}
		}
		if motherID != "" && motherID == parentID {
			return errors.New(usermsg.MotherFatherSamePerson)
		}
		if parent.Gender == GenderFemale {
			return errors.New(usermsg.FatherMarkedFemale)
		}
	}
	if !child.BirthDate.Valid {
		return nil
	}
	childBirth, err := parseTime(child.BirthDate.String)
	if err != nil {
		return nil
	}
	if parent.DeathDate.Valid {
		if d, err := parseTime(parent.DeathDate.String); err == nil && d.Before(childBirth) {
			return errors.New(usermsg.ParentDiedBeforeChildBirth)
		}
	}
	if parent.BirthDate.Valid {
		pb, err := parseTime(parent.BirthDate.String)
		if err != nil {
			return nil
		}
		if pb.After(childBirth) {
			return errors.New(usermsg.ParentBornAfterChildBirth)
		}
		if getAgeYearsAt(pb, childBirth) < MinParentAgeYears {
			return fmt.Errorf("%s", usermsg.ParentMinAgeAtChildBirth(MinParentAgeYears))
		}
	}
	return nil
}

func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Parse(time.RFC3339, s)
	}
	return t, nil
}

func getAgeYearsAt(birth, at time.Time) int {
	years := at.Year() - birth.Year()
	if at.Month() < birth.Month() || (at.Month() == birth.Month() && at.Day() < birth.Day()) {
		years--
	}
	return years
}
