package api

import (
	"context"
	"errors"
	"net/http"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

type PeopleHandler struct {
	People        *service.PersonService
	Relationships *service.RelationshipService
	Media         *media.Store
}

type personContextResp struct {
	Parents  []db.PersonJSON `json:"parents"`
	Children []db.PersonJSON `json:"children"`
	Spouses  []db.PersonJSON `json:"spouses"`
	Siblings []db.PersonJSON `json:"siblings"`
	Mother   *db.PersonJSON  `json:"mother,omitempty"`
	Father   *db.PersonJSON  `json:"father,omitempty"`
}

type twoPersonLink struct {
	PersonID string `json:"person_id"`
	OtherID  string `json:"other_id"`
}

type parentChildLink struct {
	ParentID string `json:"parent_id"`
	ChildID  string `json:"child_id"`
}

func (h *PeopleHandler) List(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	people, err := h.People.List(r.Context(), treeID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, peopleToJSON(people))
}

func (h *PeopleHandler) Get(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	p, err := h.People.Get(r.Context(), treeID, id)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, db.PersonToJSON(p))
}

func (h *PeopleHandler) Create(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	var body service.CreatePersonInput
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	p, err := h.People.Create(r.Context(), treeID, body)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, db.PersonToJSON(p))
}

func (h *PeopleHandler) Patch(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	var body struct {
		GivenName  *string `json:"given_name"`
		FamilyName *string `json:"family_name"`
		Gender     *int    `json:"gender"`
		BirthDate  *string `json:"birth_date"`
		DeathDate  *string `json:"death_date"`
		Notes      *string `json:"notes"`
		PhotoPath  *string `json:"photo_path"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	p, err := h.People.Patch(r.Context(), treeID, id, service.PersonPatch{
		GivenName: body.GivenName, FamilyName: body.FamilyName, Gender: body.Gender,
		BirthDate: body.BirthDate, DeathDate: body.DeathDate, Notes: body.Notes, PhotoPath: body.PhotoPath,
	})
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, db.PersonToJSON(p))
}

func (h *PeopleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	ctx := r.Context()
	if h.Media != nil {
		paths, err := h.People.AttachmentPaths(ctx, treeID, id)
		if err != nil {
			writeInternalError(w, err)
			return
		}
		if err := h.People.Delete(ctx, treeID, id); err != nil {
			writeInternalError(w, err)
			return
		}
		for _, p := range paths {
			_ = h.Media.Remove(p)
		}
	} else if err := h.People.Delete(ctx, treeID, id); err != nil {
		writeInternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PeopleHandler) Context(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	ctx, err := h.Relationships.PersonContext(r.Context(), treeID, id)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	resp := personContextResp{
		Parents:  peopleToJSON(ctx.Parents),
		Children: peopleToJSON(ctx.Children),
		Spouses:  peopleToJSON(ctx.Spouses),
		Siblings: peopleToJSON(ctx.Siblings),
	}
	if ctx.Mother != nil {
		j := db.PersonToJSON(*ctx.Mother)
		resp.Mother = &j
	}
	if ctx.Father != nil {
		j := db.PersonToJSON(*ctx.Father)
		resp.Father = &j
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *PeopleHandler) ListRelationships(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	rels, err := h.Relationships.ListRelationships(r.Context(), treeID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rels)
}

func (h *PeopleHandler) LinkSpouse(w http.ResponseWriter, r *http.Request) {
	h.linkTwo(w, r, func(ctx context.Context, treeID, a, b string) error {
		return h.Relationships.LinkSpouse(ctx, treeID, a, b)
	})
}

func (h *PeopleHandler) LinkSibling(w http.ResponseWriter, r *http.Request) {
	h.linkTwo(w, r, func(ctx context.Context, treeID, a, b string) error {
		return h.Relationships.LinkSibling(ctx, treeID, a, b)
	})
}

func (h *PeopleHandler) LinkMotherChild(w http.ResponseWriter, r *http.Request) {
	h.linkParentChild(w, r, h.Relationships.LinkMotherChild)
}

func (h *PeopleHandler) LinkFatherChild(w http.ResponseWriter, r *http.Request) {
	h.linkParentChild(w, r, h.Relationships.LinkFatherChild)
}

func (h *PeopleHandler) UnlinkSpouse(w http.ResponseWriter, r *http.Request) {
	h.linkTwo(w, r, func(ctx context.Context, treeID, a, b string) error {
		return h.Relationships.UnlinkSpouse(ctx, treeID, a, b)
	})
}

func (h *PeopleHandler) UnlinkSibling(w http.ResponseWriter, r *http.Request) {
	h.linkTwo(w, r, func(ctx context.Context, treeID, a, b string) error {
		return h.Relationships.UnlinkSibling(ctx, treeID, a, b)
	})
}

func (h *PeopleHandler) UnlinkParentChild(w http.ResponseWriter, r *http.Request) {
	h.unlinkParentChild(w, r, h.Relationships.UnlinkParentChild)
}

func (h *PeopleHandler) UnlinkMotherChild(w http.ResponseWriter, r *http.Request) {
	h.unlinkParentChild(w, r, h.Relationships.UnlinkMotherChild)
}

func (h *PeopleHandler) UnlinkFatherChild(w http.ResponseWriter, r *http.Request) {
	h.unlinkParentChild(w, r, h.Relationships.UnlinkFatherChild)
}

func (h *PeopleHandler) linkTwo(w http.ResponseWriter, r *http.Request, fn func(context.Context, string, string, string) error) {
	treeID := chi.URLParam(r, "treeID")
	var body twoPersonLink
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	if err := fn(r.Context(), treeID, body.PersonID, body.OtherID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PeopleHandler) linkParentChild(w http.ResponseWriter, r *http.Request, fn func(context.Context, string, string, string) error) {
	treeID := chi.URLParam(r, "treeID")
	var body parentChildLink
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	if err := fn(r.Context(), treeID, body.ParentID, body.ChildID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PeopleHandler) unlinkParentChild(w http.ResponseWriter, r *http.Request, fn func(context.Context, string, string, string) error) {
	treeID := chi.URLParam(r, "treeID")
	var body parentChildLink
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	if err := fn(r.Context(), treeID, body.ParentID, body.ChildID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func peopleToJSON(pp []db.Person) []db.PersonJSON {
	out := make([]db.PersonJSON, 0, len(pp))
	for _, p := range pp {
		out = append(out, db.PersonToJSON(p))
	}
	return out
}
