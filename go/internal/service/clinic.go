// Package service holds the business operations of ClinicServiceImpl and UserServiceImpl, including the
// transaction boundaries and the cascade rules Hibernate applied in Java.
package service

import (
	"context"
	"regexp"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/repository"
)

// Pool is the subset of *pgxpool.Pool the services use.
type Pool interface {
	db.Querier
	db.TxBeginner
}

// Clinic is the Go counterpart of ClinicServiceImpl.
type Clinic struct{ pool Pool }

func NewClinic(pool Pool) *Clinic { return &Clinic{pool: pool} }

func (c *Clinic) read() *repository.Repository { return repository.New(c.pool) }

func (c *Clinic) tx(ctx context.Context, fn func(r *repository.Repository) error) error {
	return db.InTx(ctx, c.pool, func(q db.Querier) error { return fn(repository.New(q)) })
}

// Hibernate re-validates entities with Bean Validation before writing them. These are the entity
// constraints the DTO rules do not already cover.
var telephone10 = regexp.MustCompile(`^[0-9]{10}$`)

func ownerEntityValid(o model.Owner) bool {
	return telephone10.MatchString(o.Telephone) && o.FirstName != "" && o.LastName != "" && o.Address != "" && o.City != ""
}

func petEntityValid(p model.Pet) bool { return p.Name != "" }

// Java exception names for entity validation failures: on insert Hibernate throws directly, on update
// the failure happens at commit and Spring wraps it.
const (
	insertInvalid   = "ConstraintViolationException"
	updateInvalid   = "TransactionSystemException"
	staleMerge      = "ObjectOptimisticLockingFailureException"
	missingRelation = "ObjectRetrievalFailureException"
)

// ---- owners ----

func (c *Clinic) ListOwners(ctx context.Context, lastName *string) ([]model.Owner, error) {
	if lastName == nil {
		return c.read().FindAllOwners(ctx)
	}
	return c.read().FindOwnersByLastName(ctx, *lastName)
}

func (c *Clinic) FindOwner(ctx context.Context, id int) (*model.Owner, error) {
	return found(c.read().FindOwner(ctx, id))
}

func (c *Clinic) AddOwner(ctx context.Context, o *model.Owner) error {
	if !ownerEntityValid(*o) {
		return apperr.New(insertInvalid)
	}
	o.Pets = []model.Pet{}
	return c.read().InsertOwner(ctx, o)
}

// UpdateOwner copies the editable fields onto the stored owner and returns it with its pets.
func (c *Clinic) UpdateOwner(ctx context.Context, id int, in model.Owner) (*model.Owner, error) {
	o, err := c.FindOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	o.FirstName, o.LastName, o.Address, o.City, o.Telephone = in.FirstName, in.LastName, in.Address, in.City, in.Telephone
	if !ownerEntityValid(*o) {
		return nil, apperr.New(updateInvalid)
	}
	return o, c.read().UpdateOwner(ctx, *o)
}

// DeleteOwner cascades like Owner.pets (CascadeType.ALL) -> Pet.visits and Pet.type (CascadeType.ALL):
// each pet's visits, the pet, then the pet's type, so a type still used elsewhere fails the delete.
func (c *Clinic) DeleteOwner(ctx context.Context, id int) error {
	return c.tx(ctx, func(r *repository.Repository) error {
		o, err := found(r.FindOwner(ctx, id))
		if err != nil {
			return err
		}
		for _, p := range o.Pets {
			if err := deletePet(ctx, r, p.ID); err != nil {
				return err
			}
			if err := r.DeletePetTypeRow(ctx, p.Type.ID); err != nil {
				return err
			}
		}
		return r.DeleteOwnerRow(ctx, id)
	})
}

// ---- pets ----

func (c *Clinic) ListPets(ctx context.Context) ([]model.Pet, error) { return c.read().FindAllPets(ctx) }

func (c *Clinic) FindPet(ctx context.Context, id int) (*model.Pet, error) {
	return found(c.read().FindPet(ctx, id))
}

// resolveType mirrors savePet: the type is reloaded by id, and an unknown id leaves it null so the
// NOT NULL constraint on pets.type_id rejects the write.
func resolveType(ctx context.Context, r *repository.Repository, p *model.Pet) error {
	t, err := r.FindPetType(ctx, p.Type.ID)
	if err != nil {
		return err
	}
	if t == nil {
		p.Type = model.PetType{}
	} else {
		p.Type = *t
	}
	return nil
}

func (c *Clinic) AddPetToOwner(ctx context.Context, ownerID int, p model.Pet) (*model.Pet, error) {
	if _, err := c.FindOwner(ctx, ownerID); err != nil {
		return nil, err
	}
	r := c.read()
	if err := resolveType(ctx, r, &p); err != nil {
		return nil, err
	}
	if !petEntityValid(p) {
		return nil, apperr.New(insertInvalid)
	}
	p.OwnerID, p.Visits = &ownerID, []model.Visit{}
	return &p, r.InsertPet(ctx, &p)
}

func (c *Clinic) FindOwnersPet(ctx context.Context, ownerID, petID int) (*model.Pet, error) {
	o, err := c.FindOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	for i := range o.Pets {
		if o.Pets[i].ID == petID {
			return &o.Pets[i], nil
		}
	}
	return nil, apperr.ErrNotFound
}

func (c *Clinic) UpdateOwnersPet(ctx context.Context, ownerID, petID int, in model.Pet) error {
	if _, err := c.FindOwner(ctx, ownerID); err != nil {
		return err
	}
	_, err := c.UpdatePet(ctx, petID, in)
	return err
}

// UpdatePet copies name, birth date and type onto the stored pet and returns it with its visits.
func (c *Clinic) UpdatePet(ctx context.Context, id int, in model.Pet) (*model.Pet, error) {
	p, err := c.FindPet(ctx, id)
	if err != nil {
		return nil, err
	}
	r := c.read()
	p.Name, p.BirthDate, p.Type = in.Name, in.BirthDate, in.Type
	if err := resolveType(ctx, r, p); err != nil {
		return nil, err
	}
	if !petEntityValid(*p) {
		return nil, apperr.New(updateInvalid)
	}
	return p, r.UpdatePet(ctx, *p)
}

func deletePet(ctx context.Context, r *repository.Repository, id int) error {
	if err := r.DeleteVisitsOfPet(ctx, id); err != nil {
		return err
	}
	return r.DeletePetRow(ctx, id)
}

func (c *Clinic) DeletePet(ctx context.Context, id int) error {
	return c.tx(ctx, func(r *repository.Repository) error {
		if _, err := found(r.FindPet(ctx, id)); err != nil {
			return err
		}
		return deletePet(ctx, r, id)
	})
}

// ---- visits ----

func (c *Clinic) ListVisits(ctx context.Context) ([]model.Visit, error) {
	return c.read().FindAllVisits(ctx)
}

func (c *Clinic) FindVisit(ctx context.Context, id int) (*model.Visit, error) {
	return found(c.read().FindVisit(ctx, id))
}

// SaveVisit inserts a new visit, or (when the client sent an id) behaves like em.merge: overwrite an
// existing row, fail for an unknown id or an unknown pet.
func (c *Clinic) SaveVisit(ctx context.Context, id *int, v model.Visit) (model.Visit, error) {
	if id == nil {
		return v, c.read().InsertVisit(ctx, &v)
	}
	v.ID = *id
	err := c.tx(ctx, func(r *repository.Repository) error {
		if existing, err := r.FindVisit(ctx, v.ID); err != nil {
			return err
		} else if existing == nil {
			return apperr.New(staleMerge)
		}
		if pet, err := r.FindPet(ctx, v.PetID); err != nil {
			return err
		} else if pet == nil {
			return apperr.New(missingRelation)
		}
		_, err := r.UpdateVisit(ctx, v)
		return err
	})
	return v, err
}

func (c *Clinic) UpdateVisit(ctx context.Context, id int, in model.Visit) (*model.Visit, error) {
	v, err := c.FindVisit(ctx, id)
	if err != nil {
		return nil, err
	}
	v.Date, v.Description = in.Date, in.Description
	_, err = c.read().UpdateVisit(ctx, *v)
	return v, err
}

func (c *Clinic) DeleteVisit(ctx context.Context, id int) error {
	if _, err := c.FindVisit(ctx, id); err != nil {
		return err
	}
	return c.read().DeleteVisit(ctx, id)
}

// ---- pet types ----

func (c *Clinic) ListPetTypes(ctx context.Context) ([]model.PetType, error) {
	return c.read().FindAllPetTypes(ctx)
}

func (c *Clinic) FindPetType(ctx context.Context, id int) (*model.PetType, error) {
	return found(c.read().FindPetType(ctx, id))
}

func (c *Clinic) AddPetType(ctx context.Context, t *model.PetType) error {
	return c.read().InsertPetType(ctx, t)
}

func (c *Clinic) UpdatePetType(ctx context.Context, id int, name string) (*model.PetType, error) {
	t, err := c.FindPetType(ctx, id)
	if err != nil {
		return nil, err
	}
	t.Name = name
	return t, c.read().UpdatePetType(ctx, *t)
}

// DeletePetType removes the pets of that type (and their visits) first, like the Java repository.
func (c *Clinic) DeletePetType(ctx context.Context, id int) error {
	return c.tx(ctx, func(r *repository.Repository) error {
		if _, err := found(r.FindPetType(ctx, id)); err != nil {
			return err
		}
		pets, err := r.FindPetsByType(ctx, id)
		if err != nil {
			return err
		}
		for _, p := range pets {
			if err := deletePet(ctx, r, p.ID); err != nil {
				return err
			}
		}
		return r.DeletePetTypeRow(ctx, id)
	})
}

// ---- specialties ----

func (c *Clinic) ListSpecialties(ctx context.Context) ([]model.Specialty, error) {
	return c.read().FindAllSpecialties(ctx)
}

func (c *Clinic) FindSpecialty(ctx context.Context, id int) (*model.Specialty, error) {
	return found(c.read().FindSpecialty(ctx, id))
}

// SaveSpecialty inserts, or merges when the client sent an id.
func (c *Clinic) SaveSpecialty(ctx context.Context, id *int, s model.Specialty) (model.Specialty, error) {
	if id == nil {
		return s, c.read().InsertSpecialty(ctx, &s)
	}
	s.ID = *id
	ok, err := c.read().UpdateSpecialty(ctx, s)
	if err == nil && !ok {
		err = apperr.New(staleMerge)
	}
	return s, err
}

func (c *Clinic) UpdateSpecialty(ctx context.Context, id int, name string) (*model.Specialty, error) {
	s, err := c.FindSpecialty(ctx, id)
	if err != nil {
		return nil, err
	}
	s.Name = name
	_, err = c.read().UpdateSpecialty(ctx, *s)
	return s, err
}

// DeleteSpecialty deletes the row before its vet links, as Hibernate flushed it: a specialty still
// assigned to a vet fails with a foreign-key violation.
func (c *Clinic) DeleteSpecialty(ctx context.Context, id int) error {
	return c.tx(ctx, func(r *repository.Repository) error {
		if _, err := found(r.FindSpecialty(ctx, id)); err != nil {
			return err
		}
		if err := r.DeleteSpecialtyRow(ctx, id); err != nil {
			return err
		}
		return r.DeleteSpecialtyLinks(ctx, id)
	})
}

// ---- vets ----

func (c *Clinic) ListVets(ctx context.Context) ([]model.Vet, error) { return c.read().FindAllVets(ctx) }

func (c *Clinic) FindVet(ctx context.Context, id int) (*model.Vet, error) {
	return found(c.read().FindVet(ctx, id))
}

// resolveSpecialties mirrors the controllers: a non-empty list is replaced by the stored specialties
// whose names match; unknown names are dropped silently.
func resolveSpecialties(ctx context.Context, r *repository.Repository, v *model.Vet) error {
	if len(v.Specialties) == 0 {
		v.Specialties = []model.Specialty{}
		return nil
	}
	names := make([]string, len(v.Specialties))
	for i, s := range v.Specialties {
		names[i] = s.Name
	}
	specs, err := r.FindSpecialtiesByNames(ctx, names)
	if err != nil {
		return err
	}
	v.Specialties = specs
	return nil
}

// SaveVet inserts a vet, or merges when the client sent an id.
func (c *Clinic) SaveVet(ctx context.Context, id *int, v model.Vet) (model.Vet, error) {
	err := c.tx(ctx, func(r *repository.Repository) error {
		if err := resolveSpecialties(ctx, r, &v); err != nil {
			return err
		}
		if id == nil {
			if err := r.InsertVet(ctx, &v); err != nil {
				return err
			}
		} else {
			v.ID = *id
			if ok, err := r.UpdateVet(ctx, v); err != nil {
				return err
			} else if !ok {
				return apperr.New(staleMerge)
			}
		}
		return r.ReplaceVetSpecialties(ctx, v.ID, v.Specialties)
	})
	return v, err
}

func (c *Clinic) UpdateVet(ctx context.Context, id int, in model.Vet) (*model.Vet, error) {
	if _, err := c.FindVet(ctx, id); err != nil {
		return nil, err
	}
	v, err := c.SaveVet(ctx, &id, in)
	return &v, err
}

func (c *Clinic) DeleteVet(ctx context.Context, id int) error {
	return c.tx(ctx, func(r *repository.Repository) error {
		if _, err := found(r.FindVet(ctx, id)); err != nil {
			return err
		}
		if err := r.DeleteVetLinks(ctx, id); err != nil {
			return err
		}
		return r.DeleteVetRow(ctx, id)
	})
}

func found[T any](v *T, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, apperr.ErrNotFound
	}
	return v, nil
}
