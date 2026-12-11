// Package repository is the Go counterpart of the Java repository layer: one method per query, plain SQL,
// every collection loaded explicitly. Results are ordered by id, which is what the Java app returns on a
// fresh database (it issues no ORDER BY); the entity-level sort rules live in package model.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
)

type Repository struct {
	q db.Querier
}

// New binds the repository to a pool (auto-commit) or to a transaction from db.InTx.
func New(q db.Querier) *Repository { return &Repository{q: q} }

func (r *Repository) exec(ctx context.Context, sql string, args ...any) (int64, error) {
	tag, err := r.q.Exec(ctx, sql, args...)
	if err != nil {
		return 0, db.Classify(err)
	}
	return tag.RowsAffected(), nil
}

func (r *Repository) insertReturningID(ctx context.Context, sql string, args ...any) (int, error) {
	var id int
	if err := r.q.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, db.Classify(err)
	}
	return id, nil
}

func collect[T any](rows pgx.Rows, err error, scan func(pgx.Rows) (T, error)) ([]T, error) {
	if err != nil {
		return nil, db.Classify(err)
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, db.Classify(rows.Err())
}

func first[T any](items []T, err error) (*T, error) {
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

func nullableID(id int) *int {
	if id == 0 {
		return nil
	}
	return &id
}

// ---- owners ----

const ownerSelect = "SELECT id, first_name, last_name, address, city, telephone FROM owners"

func scanOwner(rows pgx.Rows) (model.Owner, error) {
	var o model.Owner
	err := rows.Scan(&o.ID, &o.FirstName, &o.LastName, &o.Address, &o.City, &o.Telephone)
	return o, err
}

func (r *Repository) owners(ctx context.Context, where string, args ...any) ([]model.Owner, error) {
	rows, err := r.q.Query(ctx, ownerSelect+" "+where+" ORDER BY id", args...)
	owners, err := collect(rows, err, scanOwner)
	if err != nil || len(owners) == 0 {
		return owners, err
	}
	ids := make([]int, len(owners))
	for i, o := range owners {
		ids[i] = o.ID
	}
	pets, err := r.pets(ctx, "WHERE p.owner_id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	byOwner := map[int][]model.Pet{}
	for _, p := range pets {
		byOwner[*p.OwnerID] = append(byOwner[*p.OwnerID], p)
	}
	for i := range owners {
		owners[i].Pets = append([]model.Pet{}, byOwner[owners[i].ID]...)
	}
	return owners, nil
}

func (r *Repository) FindAllOwners(ctx context.Context) ([]model.Owner, error) {
	return r.owners(ctx, "")
}

// FindOwnersByLastName mirrors "owner.lastName LIKE :lastName%" (prefix, case-sensitive, wildcards not escaped).
func (r *Repository) FindOwnersByLastName(ctx context.Context, lastName string) ([]model.Owner, error) {
	return r.owners(ctx, "WHERE last_name LIKE $1 || '%'", lastName)
}

func (r *Repository) FindOwner(ctx context.Context, id int) (*model.Owner, error) {
	return first(r.owners(ctx, "WHERE id = $1", id))
}

func (r *Repository) InsertOwner(ctx context.Context, o *model.Owner) error {
	id, err := r.insertReturningID(ctx,
		"INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		o.FirstName, o.LastName, o.Address, o.City, o.Telephone)
	o.ID = id
	return err
}

func (r *Repository) UpdateOwner(ctx context.Context, o model.Owner) error {
	_, err := r.exec(ctx,
		"UPDATE owners SET first_name = $2, last_name = $3, address = $4, city = $5, telephone = $6 WHERE id = $1",
		o.ID, o.FirstName, o.LastName, o.Address, o.City, o.Telephone)
	return err
}

func (r *Repository) DeleteOwnerRow(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM owners WHERE id = $1", id)
	return err
}

// ---- pets ----

const petSelect = "SELECT p.id, p.name, p.birth_date, p.owner_id, t.id, t.name FROM pets p JOIN types t ON t.id = p.type_id"

func scanPet(rows pgx.Rows) (model.Pet, error) {
	var p model.Pet
	err := rows.Scan(&p.ID, &p.Name, &p.BirthDate, &p.OwnerID, &p.Type.ID, &p.Type.Name)
	return p, err
}

func (r *Repository) pets(ctx context.Context, where string, args ...any) ([]model.Pet, error) {
	rows, err := r.q.Query(ctx, petSelect+" "+where+" ORDER BY p.id", args...)
	pets, err := collect(rows, err, scanPet)
	if err != nil || len(pets) == 0 {
		return pets, err
	}
	ids := make([]int, len(pets))
	for i, p := range pets {
		ids[i] = p.ID
	}
	visits, err := r.visits(ctx, "WHERE pet_id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	byPet := map[int][]model.Visit{}
	for _, v := range visits {
		byPet[v.PetID] = append(byPet[v.PetID], v)
	}
	for i := range pets {
		pets[i].Visits = append([]model.Visit{}, byPet[pets[i].ID]...)
	}
	return pets, nil
}

func (r *Repository) FindAllPets(ctx context.Context) ([]model.Pet, error) { return r.pets(ctx, "") }

func (r *Repository) FindPet(ctx context.Context, id int) (*model.Pet, error) {
	return first(r.pets(ctx, "WHERE p.id = $1", id))
}

func (r *Repository) FindPetsByType(ctx context.Context, typeID int) ([]model.Pet, error) {
	return r.pets(ctx, "WHERE p.type_id = $1", typeID)
}

// InsertPet stores a pet; a zero Type.ID is written as NULL so the NOT NULL constraint reports it, as in Java.
func (r *Repository) InsertPet(ctx context.Context, p *model.Pet) error {
	id, err := r.insertReturningID(ctx,
		"INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES ($1, $2, $3, $4) RETURNING id",
		p.Name, p.BirthDate, nullableID(p.Type.ID), p.OwnerID)
	p.ID = id
	return err
}

func (r *Repository) UpdatePet(ctx context.Context, p model.Pet) error {
	_, err := r.exec(ctx, "UPDATE pets SET name = $2, birth_date = $3, type_id = $4, owner_id = $5 WHERE id = $1",
		p.ID, p.Name, p.BirthDate, nullableID(p.Type.ID), p.OwnerID)
	return err
}

func (r *Repository) DeletePetRow(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM pets WHERE id = $1", id)
	return err
}

// ---- visits ----

const visitSelect = "SELECT id, pet_id, visit_date, description FROM visits"

func scanVisit(rows pgx.Rows) (model.Visit, error) {
	var v model.Visit
	var petID *int
	err := rows.Scan(&v.ID, &petID, &v.Date, &v.Description)
	if petID != nil {
		v.PetID = *petID
	}
	return v, err
}

func (r *Repository) visits(ctx context.Context, where string, args ...any) ([]model.Visit, error) {
	rows, err := r.q.Query(ctx, visitSelect+" "+where+" ORDER BY id", args...)
	return collect(rows, err, scanVisit)
}

func (r *Repository) FindAllVisits(ctx context.Context) ([]model.Visit, error) {
	return r.visits(ctx, "")
}

func (r *Repository) FindVisit(ctx context.Context, id int) (*model.Visit, error) {
	return first(r.visits(ctx, "WHERE id = $1", id))
}

func (r *Repository) InsertVisit(ctx context.Context, v *model.Visit) error {
	id, err := r.insertReturningID(ctx,
		"INSERT INTO visits (pet_id, visit_date, description) VALUES ($1, $2, $3) RETURNING id",
		nullableID(v.PetID), v.Date, v.Description)
	v.ID = id
	return err
}

// UpdateVisit reports whether a row with that id existed.
func (r *Repository) UpdateVisit(ctx context.Context, v model.Visit) (bool, error) {
	n, err := r.exec(ctx, "UPDATE visits SET pet_id = $2, visit_date = $3, description = $4 WHERE id = $1",
		v.ID, nullableID(v.PetID), v.Date, v.Description)
	return n > 0, err
}

func (r *Repository) DeleteVisit(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM visits WHERE id = $1", id)
	return err
}

func (r *Repository) DeleteVisitsOfPet(ctx context.Context, petID int) error {
	_, err := r.exec(ctx, "DELETE FROM visits WHERE pet_id = $1", petID)
	return err
}

// ---- pet types ----

func scanNamed(rows pgx.Rows) (model.PetType, error) {
	var t model.PetType
	err := rows.Scan(&t.ID, &t.Name)
	return t, err
}

func (r *Repository) petTypes(ctx context.Context, where string, args ...any) ([]model.PetType, error) {
	rows, err := r.q.Query(ctx, "SELECT id, name FROM types "+where+" ORDER BY id", args...)
	return collect(rows, err, scanNamed)
}

func (r *Repository) FindAllPetTypes(ctx context.Context) ([]model.PetType, error) {
	return r.petTypes(ctx, "")
}

func (r *Repository) FindPetType(ctx context.Context, id int) (*model.PetType, error) {
	return first(r.petTypes(ctx, "WHERE id = $1", id))
}

func (r *Repository) InsertPetType(ctx context.Context, t *model.PetType) error {
	id, err := r.insertReturningID(ctx, "INSERT INTO types (name) VALUES ($1) RETURNING id", t.Name)
	t.ID = id
	return err
}

func (r *Repository) UpdatePetType(ctx context.Context, t model.PetType) error {
	_, err := r.exec(ctx, "UPDATE types SET name = $2 WHERE id = $1", t.ID, t.Name)
	return err
}

func (r *Repository) DeletePetTypeRow(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM types WHERE id = $1", id)
	return err
}

// ---- specialties ----

func (r *Repository) specialties(ctx context.Context, where string, args ...any) ([]model.Specialty, error) {
	rows, err := r.q.Query(ctx, "SELECT id, name FROM specialties "+where+" ORDER BY id", args...)
	return collect(rows, err, func(rows pgx.Rows) (model.Specialty, error) {
		var s model.Specialty
		err := rows.Scan(&s.ID, &s.Name)
		return s, err
	})
}

func (r *Repository) FindAllSpecialties(ctx context.Context) ([]model.Specialty, error) {
	return r.specialties(ctx, "")
}

func (r *Repository) FindSpecialty(ctx context.Context, id int) (*model.Specialty, error) {
	return first(r.specialties(ctx, "WHERE id = $1", id))
}

// FindSpecialtiesByNames mirrors Spring Data's derived query findSpecialtiesByNameIn: unknown names are ignored.
func (r *Repository) FindSpecialtiesByNames(ctx context.Context, names []string) ([]model.Specialty, error) {
	return r.specialties(ctx, "WHERE name = ANY($1)", names)
}

func (r *Repository) InsertSpecialty(ctx context.Context, s *model.Specialty) error {
	id, err := r.insertReturningID(ctx, "INSERT INTO specialties (name) VALUES ($1) RETURNING id", s.Name)
	s.ID = id
	return err
}

func (r *Repository) UpdateSpecialty(ctx context.Context, s model.Specialty) (bool, error) {
	n, err := r.exec(ctx, "UPDATE specialties SET name = $2 WHERE id = $1", s.ID, s.Name)
	return n > 0, err
}

func (r *Repository) DeleteSpecialtyRow(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM specialties WHERE id = $1", id)
	return err
}

func (r *Repository) DeleteSpecialtyLinks(ctx context.Context, specialtyID int) error {
	_, err := r.exec(ctx, "DELETE FROM vet_specialties WHERE specialty_id = $1", specialtyID)
	return err
}

// ---- vets ----

func (r *Repository) vets(ctx context.Context, where string, args ...any) ([]model.Vet, error) {
	rows, err := r.q.Query(ctx, "SELECT id, first_name, last_name FROM vets "+where+" ORDER BY id", args...)
	vets, err := collect(rows, err, func(rows pgx.Rows) (model.Vet, error) {
		var v model.Vet
		err := rows.Scan(&v.ID, &v.FirstName, &v.LastName)
		return v, err
	})
	if err != nil || len(vets) == 0 {
		return vets, err
	}
	ids := make([]int, len(vets))
	for i, v := range vets {
		ids[i] = v.ID
	}
	type link struct {
		vetID int
		spec  model.Specialty
	}
	rows, err = r.q.Query(ctx, `SELECT vs.vet_id, s.id, s.name FROM vet_specialties vs
		JOIN specialties s ON s.id = vs.specialty_id WHERE vs.vet_id = ANY($1) ORDER BY s.id`, ids)
	links, err := collect(rows, err, func(rows pgx.Rows) (link, error) {
		var l link
		err := rows.Scan(&l.vetID, &l.spec.ID, &l.spec.Name)
		return l, err
	})
	if err != nil {
		return nil, err
	}
	byVet := map[int][]model.Specialty{}
	for _, l := range links {
		byVet[l.vetID] = append(byVet[l.vetID], l.spec)
	}
	for i := range vets {
		vets[i].Specialties = append([]model.Specialty{}, byVet[vets[i].ID]...)
	}
	return vets, nil
}

func (r *Repository) FindAllVets(ctx context.Context) ([]model.Vet, error) { return r.vets(ctx, "") }

func (r *Repository) FindVet(ctx context.Context, id int) (*model.Vet, error) {
	return first(r.vets(ctx, "WHERE id = $1", id))
}

func (r *Repository) InsertVet(ctx context.Context, v *model.Vet) error {
	id, err := r.insertReturningID(ctx, "INSERT INTO vets (first_name, last_name) VALUES ($1, $2) RETURNING id",
		v.FirstName, v.LastName)
	v.ID = id
	return err
}

func (r *Repository) UpdateVet(ctx context.Context, v model.Vet) (bool, error) {
	n, err := r.exec(ctx, "UPDATE vets SET first_name = $2, last_name = $3 WHERE id = $1", v.ID, v.FirstName, v.LastName)
	return n > 0, err
}

// ReplaceVetSpecialties rewrites the join rows the way Hibernate recreates a @ManyToMany set.
func (r *Repository) ReplaceVetSpecialties(ctx context.Context, vetID int, specs []model.Specialty) error {
	if err := r.DeleteVetLinks(ctx, vetID); err != nil {
		return err
	}
	for _, s := range specs {
		if _, err := r.exec(ctx, "INSERT INTO vet_specialties (vet_id, specialty_id) VALUES ($1, $2)", vetID, s.ID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) DeleteVetLinks(ctx context.Context, vetID int) error {
	_, err := r.exec(ctx, "DELETE FROM vet_specialties WHERE vet_id = $1", vetID)
	return err
}

func (r *Repository) DeleteVetRow(ctx context.Context, id int) error {
	_, err := r.exec(ctx, "DELETE FROM vets WHERE id = $1", id)
	return err
}

// ---- users ----

func (r *Repository) FindUser(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	err := r.q.QueryRow(ctx, "SELECT username, password, enabled FROM users WHERE username = $1", username).
		Scan(&u.Username, &u.Password, &u.Enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, db.Classify(err)
	}
	rows, err := r.q.Query(ctx, "SELECT role FROM roles WHERE username = $1 ORDER BY id", username)
	u.Roles, err = collect(rows, err, func(rows pgx.Rows) (model.Role, error) {
		var role model.Role
		err := rows.Scan(&role.Name)
		return role, err
	})
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// InsertUser writes enabled verbatim: a nil value becomes NULL and trips the NOT NULL constraint, as with Hibernate.
func (r *Repository) InsertUser(ctx context.Context, u model.User) error {
	_, err := r.exec(ctx, "INSERT INTO users (username, password, enabled) VALUES ($1, $2, $3)", u.Username, u.Password, u.Enabled)
	return err
}

func (r *Repository) UpdateUser(ctx context.Context, u model.User) error {
	_, err := r.exec(ctx, "UPDATE users SET password = $2, enabled = $3 WHERE username = $1", u.Username, u.Password, u.Enabled)
	return err
}

func (r *Repository) InsertRole(ctx context.Context, username, role string) error {
	_, err := r.exec(ctx, "INSERT INTO roles (username, role) VALUES ($1, $2)", username, role)
	return err
}
