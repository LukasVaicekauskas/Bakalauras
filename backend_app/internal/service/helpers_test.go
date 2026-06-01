package service

import (
	"testing"

	"familytree/backend/internal/db"
)

func rel(parentID, childID string, typ int) db.Relationship {
	return db.Relationship{
		ID:             "r-" + parentID + "-" + childID,
		SourcePersonID: parentID,
		TargetPersonID: childID,
		Type:           typ,
	}
}

func symSpouse(a, b string) db.Relationship {
	return db.Relationship{
		ID:             "s-" + a + "-" + b,
		SourcePersonID: a,
		TargetPersonID: b,
		Type:           RelSpouse,
	}
}

func symSibling(a, b string) db.Relationship {
	return db.Relationship{
		ID:             "si-" + a + "-" + b,
		SourcePersonID: a,
		TargetPersonID: b,
		Type:           RelSibling,
	}
}

func TestShareAParent(t *testing.T) {
	rels := []db.Relationship{
		rel("p1", "c1", RelParentChild),
		rel("p1", "c2", RelParentChild),
	}
	if !shareAParent("c1", "c2", rels) {
		t.Fatal("expected shared parent p1")
	}
	if shareAParent("c1", "x", rels) {
		t.Fatal("x has no parents")
	}
}

func TestIsAncestorOf(t *testing.T) {
	rels := []db.Relationship{
		rel("gp", "p", RelParentChild),
		rel("p", "c", RelParentChild),
	}
	if !isAncestorOf("gp", "c", rels) {
		t.Fatal("gp should be ancestor of c")
	}
	if isAncestorOf("c", "gp", rels) {
		t.Fatal("c is not ancestor of gp")
	}
	if isAncestorOf("p", "p", rels) {
		t.Fatal("self not ancestor")
	}
}

func TestHaveCommonAncestorWithinDepth_cousins(t *testing.T) {
	rels := []db.Relationship{
		rel("gp", "p1", RelParentChild),
		rel("gp", "p2", RelParentChild),
		rel("p1", "c1", RelParentChild),
		rel("p2", "c2", RelParentChild),
	}
	if !haveCommonAncestorWithinDepth("c1", "c2", rels, 4) {
		t.Fatal("cousins share gp within depth 4")
	}
}

func TestIsAuntUncleNieceNephew(t *testing.T) {
	rels := []db.Relationship{
		rel("gp", "p1", RelParentChild),
		rel("gp", "u1", RelParentChild),
		rel("p1", "n1", RelParentChild),
	}
	if !isAuntUncleNieceNephew("u1", "n1", rels) {
		t.Fatal("u1 sibling of p1 (via gp) => aunt/uncle of n1")
	}
	if isAuntUncleNieceNephew("n1", "n1", rels) {
		t.Fatal("same person")
	}
}

func TestHasSymmetricLink_spouse(t *testing.T) {
	rels := []db.Relationship{symSpouse("a", "b")}
	if !hasSymmetricLink(rels, RelSpouse, "a", "b") {
		t.Fatal()
	}
	if !hasSymmetricLink(rels, RelSpouse, "b", "a") {
		t.Fatal("symmetric match")
	}
	if hasSymmetricLink(rels, RelSpouse, "a", "c") {
		t.Fatal()
	}
}

func TestGetParentIDs(t *testing.T) {
	rels := []db.Relationship{
		rel("m", "c", RelMotherChild),
		rel("f", "c", RelFatherChild),
	}
	ps := getParentIDs("c", rels)
	if len(ps) != 2 {
		t.Fatalf("got %d parents want 2", len(ps))
	}
	if _, ok := ps["m"]; !ok {
		t.Fatal("missing mother")
	}
	if _, ok := ps["f"]; !ok {
		t.Fatal("missing father")
	}
}

func TestIsSiblingLike_explicitAndSharedParent(t *testing.T) {
	rels := []db.Relationship{
		symSibling("a", "b"),
	}
	if !isSiblingLike("a", "b", rels) {
		t.Fatal("explicit sibling link")
	}
	rels2 := []db.Relationship{
		rel("p", "a", RelParentChild),
		rel("p", "b", RelParentChild),
	}
	if !isSiblingLike("a", "b", rels2) {
		t.Fatal("shared parent implies sibling-like")
	}
}

func TestIsSpouseOfAnyAncestor(t *testing.T) {
	rels := []db.Relationship{
		rel("gp", "p", RelParentChild),
		rel("p", "c", RelParentChild),
		symSpouse("gp", "x"),
	}
	if !isSpouseOfAnyAncestor("c", "x", rels) {
		t.Fatal("x is spouse of gp, an ancestor of c")
	}
	if isSpouseOfAnyAncestor("c", "y", rels) {
		t.Fatal("y unrelated")
	}
	if isSpouseOfAnyAncestor("c", "gp", rels) {
		t.Fatal("ancestor id itself is not a spouse-of-ancestor edge in this graph")
	}
}

func TestHaveCommonAncestorWithinDepth_nonPositive(t *testing.T) {
	rels := []db.Relationship{
		rel("gp", "p1", RelParentChild),
		rel("p1", "c1", RelParentChild),
	}
	if haveCommonAncestorWithinDepth("c1", "c2", rels, 0) {
		t.Fatal("maxDepth 0 must short-circuit to false")
	}
}
