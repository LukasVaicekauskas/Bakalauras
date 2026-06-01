package service

import (
	"familytree/backend/internal/db"
)

func isParentType(t int) bool {
	return t == RelParentChild || t == RelMotherChild || t == RelFatherChild
}

func hasSymmetricLink(rels []db.Relationship, typ int, aID, bID string) bool {
	for _, r := range rels {
		if r.Type != typ {
			continue
		}
		if (r.SourcePersonID == aID && r.TargetPersonID == bID) ||
			(r.SourcePersonID == bID && r.TargetPersonID == aID) {
			return true
		}
	}
	return false
}

func getParentIDs(personID string, rels []db.Relationship) map[string]struct{} {
	out := make(map[string]struct{})
	for _, r := range rels {
		if !isParentType(r.Type) || r.TargetPersonID != personID {
			continue
		}
		if r.SourcePersonID != "" {
			out[r.SourcePersonID] = struct{}{}
		}
	}
	return out
}

func shareAParent(aID, bID string, rels []db.Relationship) bool {
	aParents := getParentIDs(aID, rels)
	if len(aParents) == 0 {
		return false
	}
	bParents := getParentIDs(bID, rels)
	if len(bParents) == 0 {
		return false
	}
	for p := range aParents {
		if _, ok := bParents[p]; ok {
			return true
		}
	}
	return false
}

func isAncestorOf(ancestorID, descendantID string, rels []db.Relationship) bool {
	var parentEdges []struct{ Parent, Child string }
	for _, r := range rels {
		if isParentType(r.Type) {
			parentEdges = append(parentEdges, struct{ Parent, Child string }{r.SourcePersonID, r.TargetPersonID})
		}
	}
	parentsByChild := make(map[string][]string)
	for _, e := range parentEdges {
		parentsByChild[e.Child] = append(parentsByChild[e.Child], e.Parent)
	}
	seen := make(map[string]bool)
	q := []string{descendantID}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		parents := parentsByChild[cur]
		for _, p := range parents {
			if p == ancestorID {
				return true
			}
			if !seen[p] {
				seen[p] = true
				q = append(q, p)
			}
		}
	}
	return false
}

func getAncestorsTransitive(personID string, rels []db.Relationship, maxDepth int) map[string]bool {
	var parentEdges []struct{ Parent, Child string }
	for _, r := range rels {
		if isParentType(r.Type) {
			parentEdges = append(parentEdges, struct{ Parent, Child string }{r.SourcePersonID, r.TargetPersonID})
		}
	}
	parentsByChild := make(map[string][]string)
	for _, e := range parentEdges {
		parentsByChild[e.Child] = append(parentsByChild[e.Child], e.Parent)
	}
	seen := make(map[string]bool)
	q := []string{personID}
	depth := 0
	for len(q) > 0 && depth < maxDepth {
		n := len(q)
		for i := 0; i < n; i++ {
			cur := q[0]
			q = q[1:]
			for _, pid := range parentsByChild[cur] {
				if seen[pid] {
					continue
				}
				seen[pid] = true
				q = append(q, pid)
			}
		}
		depth++
	}
	return seen
}

func isSiblingLike(aID, bID string, rels []db.Relationship) bool {
	return hasSymmetricLink(rels, RelSibling, aID, bID) || shareAParent(aID, bID, rels)
}

func isAuntUncleNieceNephew(aID, bID string, rels []db.Relationship) bool {
	// True if aID is a sibling of a parent of bID (aunt/uncle ↔ niece/nephew),
	// considering both explicit sibling links and inferred siblings via shared parent.
	for pID := range getParentIDs(bID, rels) {
		if isSiblingLike(aID, pID, rels) {
			return true
		}
	}
	for pID := range getParentIDs(aID, rels) {
		if isSiblingLike(bID, pID, rels) {
			return true
		}
	}
	return false
}

func haveCommonAncestorWithinDepth(aID, bID string, rels []db.Relationship, maxDepth int) bool {
	if maxDepth <= 0 {
		return false
	}
	aAnc := getAncestorsTransitive(aID, rels, maxDepth)
	if len(aAnc) == 0 {
		return false
	}
	bAnc := getAncestorsTransitive(bID, rels, maxDepth)
	if len(bAnc) == 0 {
		return false
	}
	for id := range aAnc {
		if bAnc[id] {
			return true
		}
	}
	return false
}

func isSpouseOfAnyAncestor(descendantID, personID string, rels []db.Relationship) bool {
	// True if personID is a spouse/partner of any ancestor of descendantID.
	// This catches cases like: trying to set "you" as parent of "your father's spouse".
	anc := getAncestorsTransitive(descendantID, rels, 20)
	if len(anc) == 0 {
		return false
	}
	for aID := range anc {
		if hasSymmetricLink(rels, RelSpouse, aID, personID) {
			return true
		}
	}
	return false
}
