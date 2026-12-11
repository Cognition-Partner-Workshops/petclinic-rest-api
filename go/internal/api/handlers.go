package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/service"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/validate"
)

// Roles, as in org.springframework.samples.petclinic.security.Roles.
const (
	roleOwnerAdmin = "ROLE_OWNER_ADMIN"
	roleVetAdmin   = "ROLE_VET_ADMIN"
	roleAdmin      = "ROLE_ADMIN"
)

// Handler implements every operation of openapi.yml. Each handler follows Spring's order of checks:
// content type, path variables, body parsing, body validation, role check (@PreAuthorize), path
// variable constraints, then the service call.
type Handler struct {
	clinic   *service.Clinic
	users    *service.Users
	log      *slog.Logger
	security bool
}

func NewHandler(clinic *service.Clinic, users *service.Users, log *slog.Logger, security bool) *Handler {
	return &Handler{clinic: clinic, users: users, log: log, security: security}
}

// run calls fn and renders any error it returns.
func (h *Handler) run(w http.ResponseWriter, r *http.Request, fn func() error) {
	if err := fn(); err != nil {
		writeError(w, r, h.log, err)
	}
}

func pathID(r *http.Request, name string) (int, error) {
	n, err := strconv.ParseInt(chi.URLParam(r, name), 10, 32)
	if err != nil {
		return 0, apperr.Wrap("MethodArgumentTypeMismatchException", err)
	}
	return int(n), nil
}

// checkPathMin is the @Min(0) on path variables, enforced by method validation after @PreAuthorize.
func checkPathMin(ids ...int) error {
	for _, id := range ids {
		if id < 0 {
			return apperr.New("ConstraintViolationException")
		}
	}
	return nil
}

func (h *Handler) authorize(r *http.Request, allowed ...string) error {
	if !h.security {
		return nil
	}
	for _, have := range rolesFrom(r.Context()) {
		for _, want := range allowed {
			if have == want {
				return nil
			}
		}
	}
	return apperr.New("AuthorizationDeniedException")
}

// body reads and validates a request body (@Valid @RequestBody).
func body[T any](r *http.Request, parse func(object) (T, error), check func(T, *validate.Validator)) (T, error) {
	var zero T
	o, err := readObject(r)
	if err != nil {
		return zero, err
	}
	in, err := parse(o)
	if err != nil {
		return zero, err
	}
	var v validate.Validator
	check(in, &v)
	return in, v.Err()
}

// guard runs the steps that sit between body validation and the service call.
func (h *Handler) guard(r *http.Request, ids []int, roles ...string) error {
	if err := h.authorize(r, roles...); err != nil {
		return err
	}
	return checkPathMin(ids...)
}

func location(format string, id any) string { return fmt.Sprintf(format, id) }

// ---- owners ----

func (h *Handler) listOwners(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := h.guard(r, nil, roleOwnerAdmin); err != nil {
			return err
		}
		var lastName *string
		if values, ok := r.URL.Query()["lastName"]; ok {
			joined := strings.Join(values, ",")
			lastName = &joined
		}
		owners, err := h.clinic.ListOwners(r.Context(), lastName)
		if err != nil {
			return err
		}
		if len(owners) == 0 {
			return apperr.ErrNotFound
		}
		out, err := mapAll(owners, toOwnerOut)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) getOwner(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		id, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleOwnerAdmin); err != nil {
			return err
		}
		o, err := h.clinic.FindOwner(r.Context(), id)
		if err != nil {
			return err
		}
		out, err := toOwnerOut(*o)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) addOwner(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parseOwnerFields, ownerFieldsIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleOwnerAdmin); err != nil {
			return err
		}
		o := in.model()
		if err := h.clinic.AddOwner(r.Context(), &o); err != nil {
			return err
		}
		out, _ := toOwnerOut(o)
		writeCreated(w, location("/api/owners/%d", o.ID), out)
		return nil
	})
}

func (h *Handler) updateOwner(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		in, err := body(r, parseOwnerFields, ownerFieldsIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleOwnerAdmin); err != nil {
			return err
		}
		o, err := h.clinic.UpdateOwner(r.Context(), id, in.model())
		if err != nil {
			return err
		}
		if _, err := toOwnerOut(*o); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deleteOwner(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "ownerId", h.clinic.DeleteOwner, roleOwnerAdmin)
}

func (h *Handler) addPetToOwner(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		ownerID, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		in, err := body(r, parsePetFields, petFieldsIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{ownerID}, roleOwnerAdmin); err != nil {
			return err
		}
		p, err := h.clinic.AddPetToOwner(r.Context(), ownerID, in.model())
		if err != nil {
			return err
		}
		out, _ := toPetOut(*p)
		writeCreated(w, location("/api/pets/%d", p.ID), out)
		return nil
	})
}

func (h *Handler) getOwnersPet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		ownerID, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		petID, err := pathID(r, "petId")
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{ownerID, petID}, roleOwnerAdmin); err != nil {
			return err
		}
		p, err := h.clinic.FindOwnersPet(r.Context(), ownerID, petID)
		if err != nil {
			return err
		}
		out, err := toPetOut(*p)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) updateOwnersPet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		ownerID, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		petID, err := pathID(r, "petId")
		if err != nil {
			return err
		}
		in, err := body(r, parsePetFields, petFieldsIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{ownerID, petID}, roleOwnerAdmin); err != nil {
			return err
		}
		if err := h.clinic.UpdateOwnersPet(r.Context(), ownerID, petID, in.model()); err != nil {
			return err
		}
		writeNoContent(w)
		return nil
	})
}

func (h *Handler) addVisitToOwner(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		ownerID, err := pathID(r, "ownerId")
		if err != nil {
			return err
		}
		petID, err := pathID(r, "petId")
		if err != nil {
			return err
		}
		in, err := body(r, parseVisitFields, func(in visitFieldsIn, v *validate.Validator) { in.validate(v, "") })
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{ownerID, petID}, roleOwnerAdmin); err != nil {
			return err
		}
		v := in.model()
		v.PetID = petID
		v, err = h.clinic.SaveVisit(r.Context(), nil, v)
		if err != nil {
			return err
		}
		writeCreated(w, location("/api/visits/%d", v.ID), toVisitOut(v))
		return nil
	})
}

// ---- pets ----

func (h *Handler) listPets(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := h.guard(r, nil, roleOwnerAdmin); err != nil {
			return err
		}
		pets, err := h.clinic.ListPets(r.Context())
		if err != nil {
			return err
		}
		if len(pets) == 0 {
			return apperr.ErrNotFound
		}
		out, err := mapAll(pets, toPetOut)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) getPet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		id, err := pathID(r, "petId")
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleOwnerAdmin); err != nil {
			return err
		}
		p, err := h.clinic.FindPet(r.Context(), id)
		if err != nil {
			return err
		}
		out, err := toPetOut(*p)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) updatePet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "petId")
		if err != nil {
			return err
		}
		in, err := body(r, parsePet, petIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleOwnerAdmin); err != nil {
			return err
		}
		p, err := h.clinic.UpdatePet(r.Context(), id, in.model())
		if err != nil {
			return err
		}
		if _, err := toPetOut(*p); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deletePet(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "petId", h.clinic.DeletePet, roleOwnerAdmin)
}

// ---- visits ----

func (h *Handler) listVisits(w http.ResponseWriter, r *http.Request) {
	listAll(h, w, r, h.clinic.ListVisits, noErr(toVisitOut), roleOwnerAdmin)
}

func (h *Handler) getVisit(w http.ResponseWriter, r *http.Request) {
	getOne(h, w, r, "visitId", h.clinic.FindVisit, noErr(toVisitOut), roleOwnerAdmin)
}

func (h *Handler) addVisit(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parseVisit, func(in visitIn, v *validate.Validator) { in.validate(v, "") })
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleOwnerAdmin); err != nil {
			return err
		}
		v, err := h.clinic.SaveVisit(r.Context(), in.ID, in.model())
		if err != nil {
			return err
		}
		writeCreated(w, location("/api/visits/%d", v.ID), toVisitOut(v))
		return nil
	})
}

func (h *Handler) updateVisit(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "visitId")
		if err != nil {
			return err
		}
		in, err := body(r, parseVisitFields, func(in visitFieldsIn, v *validate.Validator) { in.validate(v, "") })
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleOwnerAdmin); err != nil {
			return err
		}
		if _, err := h.clinic.UpdateVisit(r.Context(), id, in.model()); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deleteVisit(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "visitId", h.clinic.DeleteVisit, roleOwnerAdmin)
}

// ---- pet types ----

func (h *Handler) listPetTypes(w http.ResponseWriter, r *http.Request) {
	listAll(h, w, r, h.clinic.ListPetTypes, noErr(toPetTypeOut), roleOwnerAdmin, roleVetAdmin)
}

func (h *Handler) getPetType(w http.ResponseWriter, r *http.Request) {
	getOne(h, w, r, "petTypeId", h.clinic.FindPetType, noErr(toPetTypeOut), roleOwnerAdmin, roleVetAdmin)
}

func (h *Handler) addPetType(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parsePetType, func(in petTypeIn, v *validate.Validator) { in.validate(v, "", false) })
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleVetAdmin); err != nil {
			return err
		}
		t := in.model()
		if err := h.clinic.AddPetType(r.Context(), &t); err != nil {
			return err
		}
		writeCreated(w, location("/api/pettypes/%d", t.ID), toPetTypeOut(t))
		return nil
	})
}

func (h *Handler) updatePetType(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "petTypeId")
		if err != nil {
			return err
		}
		in, err := body(r, parsePetType, func(in petTypeIn, v *validate.Validator) { in.validate(v, "", true) })
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleVetAdmin); err != nil {
			return err
		}
		if _, err := h.clinic.UpdatePetType(r.Context(), id, str(in.Name)); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deletePetType(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "petTypeId", h.clinic.DeletePetType, roleVetAdmin)
}

// ---- specialties ----

func (h *Handler) listSpecialties(w http.ResponseWriter, r *http.Request) {
	listAll(h, w, r, h.clinic.ListSpecialties, noErr(toSpecialtyOut), roleVetAdmin)
}

func (h *Handler) getSpecialty(w http.ResponseWriter, r *http.Request) {
	getOne(h, w, r, "specialtyId", h.clinic.FindSpecialty, noErr(toSpecialtyOut), roleVetAdmin)
}

func (h *Handler) addSpecialty(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parseSpecialty, func(in specialtyIn, v *validate.Validator) { in.validate(v, "") })
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleVetAdmin); err != nil {
			return err
		}
		s, err := h.clinic.SaveSpecialty(r.Context(), in.ID, in.model())
		if err != nil {
			return err
		}
		writeCreated(w, location("/api/specialties/%d", s.ID), toSpecialtyOut(s))
		return nil
	})
}

func (h *Handler) updateSpecialty(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "specialtyId")
		if err != nil {
			return err
		}
		in, err := body(r, parseSpecialty, func(in specialtyIn, v *validate.Validator) { in.validate(v, "") })
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleVetAdmin); err != nil {
			return err
		}
		if _, err := h.clinic.UpdateSpecialty(r.Context(), id, str(in.Name)); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deleteSpecialty(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "specialtyId", h.clinic.DeleteSpecialty, roleVetAdmin)
}

// ---- vets ----

func (h *Handler) listVets(w http.ResponseWriter, r *http.Request) {
	listAll(h, w, r, h.clinic.ListVets, noErr(toVetOut), roleVetAdmin)
}

func (h *Handler) getVet(w http.ResponseWriter, r *http.Request) {
	getOne(h, w, r, "vetId", h.clinic.FindVet, noErr(toVetOut), roleVetAdmin)
}

func (h *Handler) addVet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parseVet, vetIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleVetAdmin); err != nil {
			return err
		}
		if in.hasNullItem() {
			return apperr.New("NullPointerException")
		}
		v, err := h.clinic.SaveVet(r.Context(), in.ID, in.model())
		if err != nil {
			return err
		}
		writeCreated(w, location("/api/vets/%d", v.ID), toVetOut(v))
		return nil
	})
}

func (h *Handler) updateVet(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		id, err := pathID(r, "vetId")
		if err != nil {
			return err
		}
		in, err := body(r, parseVet, vetIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roleVetAdmin); err != nil {
			return err
		}
		if in.hasNullItem() {
			return apperr.New("NullPointerException")
		}
		if _, err := h.clinic.UpdateVet(r.Context(), id, in.model()); err != nil {
			return err
		}
		writeNoContentJSON(w)
		return nil
	})
}

func (h *Handler) deleteVet(w http.ResponseWriter, r *http.Request) {
	h.deleteByID(w, r, "vetId", h.clinic.DeleteVet, roleVetAdmin)
}

// ---- users ----

func (h *Handler) addUser(w http.ResponseWriter, r *http.Request) {
	h.run(w, r, func() error {
		if err := checkJSONContentType(r); err != nil {
			return err
		}
		in, err := body(r, parseUser, userIn.validate)
		if err != nil {
			return err
		}
		if err := h.guard(r, nil, roleAdmin); err != nil {
			return err
		}
		if in.nullRole {
			return apperr.New("NullPointerException")
		}
		u, err := h.users.AddUser(r.Context(), in.model())
		if err != nil {
			return err
		}
		writeCreated(w, "", toUserOut(u))
		return nil
	})
}

// ---- shared shapes ----

func listAll[T, O any](h *Handler, w http.ResponseWriter, r *http.Request, list func(ctx contextT) ([]T, error), toOut func(T) (O, error), roles ...string) {
	h.run(w, r, func() error {
		if err := h.guard(r, nil, roles...); err != nil {
			return err
		}
		items, err := list(r.Context())
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return apperr.ErrNotFound
		}
		out, err := mapAll(items, toOut)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func getOne[T, O any](h *Handler, w http.ResponseWriter, r *http.Request, param string, find func(contextT, int) (*T, error), toOut func(T) (O, error), roles ...string) {
	h.run(w, r, func() error {
		id, err := pathID(r, param)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roles...); err != nil {
			return err
		}
		item, err := find(r.Context(), id)
		if err != nil {
			return err
		}
		out, err := toOut(*item)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, out)
		return nil
	})
}

func (h *Handler) deleteByID(w http.ResponseWriter, r *http.Request, param string, del func(contextT, int) error, roles ...string) {
	h.run(w, r, func() error {
		id, err := pathID(r, param)
		if err != nil {
			return err
		}
		if err := h.guard(r, []int{id}, roles...); err != nil {
			return err
		}
		if err := del(r.Context(), id); err != nil {
			return err
		}
		writeNoContent(w)
		return nil
	})
}
