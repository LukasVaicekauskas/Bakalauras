package service

// RelationshipType enumerates stored parent/spouse/sibling edges.
const (
	RelParentChild = iota
	RelMotherChild
	RelFatherChild
	RelSpouse
	RelSibling
)

// Gender for a person record (unknown / male / female).
const (
	GenderUnknown = iota
	GenderMale
	GenderFemale
)

const MinParentAgeYears = 12
