package usermsg

import "fmt"

// Bendri API atsakymai.
const (
	Unauthorized       = "neautorizuota"
	Forbidden          = "draudžiama"
	NotFound           = "nerasta"
	InvalidJSON        = "neteisingas JSON"
	InternalError      = "vidinė klaida"
	SessionExpired     = "sesija pasibaigė"
	MissingTree        = "nenurodytas medis"
	NameRequired       = "reikalingas pavadinimas"
	DefaultTreeName    = "Mano šeimos medis"
	DuplicatePerson    = "pasikartojantis asmuo"
	InvalidCredentials = "neteisingas vartotojo vardas arba slaptažodis"
	UsernameTaken      = "vartotojo vardas jau užimtas"
	PasswordsMismatch  = "slaptažodžiai nesutampa"
	PasswordTooShort   = "slaptažodis turi būti bent 8 simbolių"
	InvalidUsername    = "neteisingas vartotojo vardas (3–32 simboliai: raidės, skaitmenys, _ ir -)"
	ReadBody           = "nepavyko nuskaityti turinio"
	EmptyBody          = "tuščias turinys"
	GedcomTreeNotEmpty = "GEDCOM importas galimas tik į tuščią medį; sukurkite naują medį"
)

// Medija.
const (
	MediaNotConfigured   = "medijos saugykla nesukonfigūruota"
	MultipartParseFailed = "nepavyko apdoroti daugiateisės formos"
	MissingFileField     = "trūksta failo lauko"
	ReadFile             = "nepavyko nuskaityti failo"
	FileTooLarge         = "failas per didelis"
	UnsupportedFileType  = "nepalaikomas failo tipas"
	InvalidStoredPath    = "neteisingas saugomas kelias"
	PathEscapesMediaRoot = "kelias išeina už medijos šaknies"
)

// Įvykiai.
const (
	EventTypeRequired          = "reikalingas įvykio tipas"
	DateTextFormat             = "data turi būti YYYY-MM-DD formatu"
	InvalidPersonBirthDate     = "neteisinga asmens gimimo data"
	InvalidPersonDeathDate     = "neteisinga asmens mirties data"
	EventDateAfterBirth        = "įvykio data turi būti gimimo dieną ar vėliau"
	EventDateBeforeDeath       = "įvykio data turi būti mirties dieną ar anksčiau"
	BirthEventAfterDeath       = "gimimo įvykis negali būti vėlesnis už mirties datą"
	DeathEventBeforeBirth      = "mirties įvykis negali būti ankstesnis už gimimo datą"
	BurialEventBeforeDeath     = "laidojimo įvykis negali būti ankstesnis už mirties datą"
	MarriageMinAge             = "santuoka galima nuo 18 metų"
)

// Genealogijos validacija (service sluoksnis).
const (
	CannotLinkToSelf              = "negalima susieti asmens su savimi"
	SiblingsCantBeMarried         = "broliai/seserys negali būti susituokę"
	AncestorDescendantAsSibling   = "negalima nustatyti protėvio ar palikuonio kaip brolio/sesers"
	AuntUncleSiblingConflict      = "negalima nustatyti tetos/dėdės ir sūnėno/dukterėčios kaip brolio/sesers"
	CousinsCantBeSiblings         = "pusbroliai/pusseserys negali būti broliais/seserimis"
	PersonDoesNotExist            = "asmuo neegzistuoja"
	CannotMarryAncestor           = "negalima tuoktis su protėviu ar palikuoniu"
	CannotMarryAuntUncle          = "negalima tuoktis su teta/dėde ir sūnėnu/dukterėčia"
	CousinsCantMarry              = "pusbroliai/pusseserys negali būti sutuoktiniais"
	CannotSetSelfAsParent         = "negalima nustatyti asmens kaip savo tėvo"
	ParentDoesNotExist            = "tėvas/motina neegzistuoja"
	ChildDoesNotExist             = "vaikas neegzistuoja"
	CannotCreateCycle             = "negalima sukurti ciklo šeimos medyje"
	SpouseCannotBeParentChild     = "sutuoktinis negali būti nustatytas kaip tėvas/vaikas"
	SiblingCannotBeParentChild    = "brolis/sesuo negali būti nustatytas kaip tėvas/vaikas"
	ParentsCannotBeSiblings       = "vaiko tėvai negali būti broliai/seserys"
	DescendantCannotBeParent      = "negalima nustatyti palikuonio kaip tėvo (sukurtų ciklą)"
	AncestorCannotBeDirectParent  = "negalima nustatyti protėvio kaip tiesioginio tėvo"
	ParentChildLinkToAncestorSpouse = "negalima nustatyti tėvo/vaiko ryšio su protėvio sutuoktiniu"
	SpousesBecomeSiblings         = "negalima pridėti tėvų taip, kad sutuoktiniai taptų broliais/seserimis"
	MotherFatherSamePerson        = "motina ir tėvas negali būti tas pats asmuo"
	MotherMarkedMale              = "pasirinkta motina pažymėta kaip vyras"
	FatherMarkedFemale            = "pasirinktas tėvas pažymėtas kaip moteris"
	ParentDiedBeforeChildBirth    = "tėvas/motina negali mirti anksčiau nei vaiko gimimo data"
	ParentBornAfterChildBirth     = "tėvas/motina negali gimti vėliau nei vaiko gimimo data"
)

func ParentMinAgeAtChildBirth(years int) string {
	return fmt.Sprintf("tėvui/motinai turi būti bent %d metų gimstant vaikui", years)
}
