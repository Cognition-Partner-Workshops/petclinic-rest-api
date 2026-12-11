package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db/dbtest"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/repository"
)

func setup(t *testing.T) (*repository.Repository, context.Context) {
	return repository.New(dbtest.New(t)), context.Background()
}

func isIntegrity(err error) bool {
	var iv *db.IntegrityViolation
	return errors.As(err, &iv)
}

func date(s string) *time.Time {
	d, _ := time.Parse(time.DateOnly, s)
	return &d
}

func TestFindOwnersWithPetsAndVisits(t *testing.T) {
	r, ctx := setup(t)
	all, err := r.FindAllOwners(ctx)
	if err != nil || len(all) != 10 {
		t.Fatalf("FindAllOwners: %d owners, err %v", len(all), err)
	}
	o, err := r.FindOwner(ctx, 6)
	if err != nil || o == nil {
		t.Fatalf("FindOwner(6): %v", err)
	}
	if o.FirstName != "Jean" || len(o.Pets) != 2 || len(o.Pets[0].Visits) != 2 || o.Pets[0].Type.Name != "cat" {
		t.Fatalf("unexpected owner 6: %+v", o)
	}
	if missing, err := r.FindOwner(ctx, 999); missing != nil || err != nil {
		t.Fatalf("FindOwner(999) = %v, %v", missing, err)
	}
}

func TestFindOwnersByLastNameIsPrefixAndCaseSensitive(t *testing.T) {
	r, ctx := setup(t)
	for prefix, want := range map[string]int{"Davis": 2, "Da": 2, "davis": 0, "": 10, "Zzz": 0} {
		got, err := r.FindOwnersByLastName(ctx, prefix)
		if err != nil || len(got) != want {
			t.Errorf("prefix %q: got %d owners (err %v), want %d", prefix, len(got), err, want)
		}
	}
}

func TestOwnerCRUD(t *testing.T) {
	r, ctx := setup(t)
	o := model.Owner{FirstName: "Ann", LastName: "Lee", Address: "1 Main", City: "X", Telephone: "1234567890"}
	if err := r.InsertOwner(ctx, &o); err != nil || o.ID != 11 {
		t.Fatalf("insert: id %d err %v", o.ID, err)
	}
	o.City = "Y"
	if err := r.UpdateOwner(ctx, o); err != nil {
		t.Fatal(err)
	}
	got, _ := r.FindOwner(ctx, o.ID)
	if got.City != "Y" || len(got.Pets) != 0 {
		t.Fatalf("after update: %+v", got)
	}
	if err := r.DeleteOwnerRow(ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.FindOwner(ctx, o.ID); got != nil {
		t.Fatal("owner not deleted")
	}
}

func TestPetConstraintsSurfaceAsIntegrityViolations(t *testing.T) {
	r, ctx := setup(t)
	owner := 1
	p := model.Pet{Name: "Rex", BirthDate: date("2020-01-01"), Type: model.PetType{ID: 999}, OwnerID: &owner}
	if err := r.InsertPet(ctx, &p); !isIntegrity(err) {
		t.Fatalf("unknown type: want integrity violation, got %v", err)
	}
	p.Type.ID = 0
	if err := r.InsertPet(ctx, &p); !isIntegrity(err) {
		t.Fatalf("missing type: want integrity violation, got %v", err)
	}
	p.Type.ID = 2
	if err := r.InsertPet(ctx, &p); err != nil {
		t.Fatal(err)
	}
	got, _ := r.FindPet(ctx, p.ID)
	if got.Type.Name != "dog" || *got.OwnerID != 1 || got.BirthDate.Format(time.DateOnly) != "2020-01-01" {
		t.Fatalf("unexpected pet %+v", got)
	}
}

func TestFailedInsertConsumesIdentityLikeJava(t *testing.T) {
	r, ctx := setup(t)
	bad := model.Visit{PetID: 999, Date: date("2024-01-01"), Description: "x"}
	if err := r.InsertVisit(ctx, &bad); !isIntegrity(err) {
		t.Fatalf("want integrity violation, got %v", err)
	}
	ok := model.Visit{PetID: 1, Description: "no date"}
	if err := r.InsertVisit(ctx, &ok); err != nil {
		t.Fatal(err)
	}
	if ok.ID != 6 { // seed has 4 visits; id 5 was consumed by the failed insert
		t.Fatalf("want id 6, got %d", ok.ID)
	}
	v, _ := r.FindVisit(ctx, 6)
	if v.Date != nil {
		t.Fatal("PostgreSQL schema allows a visit without a date")
	}
}

func TestUpdateReportsMissingRows(t *testing.T) {
	r, ctx := setup(t)
	if found, err := r.UpdateVisit(ctx, model.Visit{ID: 999, PetID: 1, Description: "x"}); found || err != nil {
		t.Fatalf("visit: found=%v err=%v", found, err)
	}
	if found, err := r.UpdateSpecialty(ctx, model.Specialty{ID: 1, Name: "radio"}); !found || err != nil {
		t.Fatalf("specialty: found=%v err=%v", found, err)
	}
	if found, err := r.UpdateVet(ctx, model.Vet{ID: 999}); found || err != nil {
		t.Fatalf("vet: found=%v err=%v", found, err)
	}
}

func TestVetsAndSpecialties(t *testing.T) {
	r, ctx := setup(t)
	v, _ := r.FindVet(ctx, 3)
	if len(v.Specialties) != 2 {
		t.Fatalf("vet 3: %+v", v)
	}
	specs, err := r.FindSpecialtiesByNames(ctx, []string{"surgery", "unknown", "radiology"})
	if err != nil || len(specs) != 2 {
		t.Fatalf("by names: %+v %v", specs, err)
	}
	if err := r.ReplaceVetSpecialties(ctx, 3, specs[:1]); err != nil {
		t.Fatal(err)
	}
	v, _ = r.FindVet(ctx, 3)
	if len(v.Specialties) != 1 || v.Specialties[0].Name != "radiology" {
		t.Fatalf("after replace: %+v", v)
	}
	// Deleting a specialty still linked to a vet violates the FK (no ON DELETE CASCADE in the PostgreSQL schema).
	if err := r.DeleteSpecialtyRow(ctx, 1); !isIntegrity(err) {
		t.Fatalf("want integrity violation, got %v", err)
	}
}

func TestPetTypeDeleteNeedsChildRowsGone(t *testing.T) {
	r, ctx := setup(t)
	if err := r.DeletePetTypeRow(ctx, 4); !isIntegrity(err) {
		t.Fatalf("type in use: want integrity violation, got %v", err)
	}
	pets, _ := r.FindPetsByType(ctx, 4)
	for _, p := range pets {
		if err := r.DeleteVisitsOfPet(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := r.DeletePetRow(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.DeletePetTypeRow(ctx, 4); err != nil {
		t.Fatal(err)
	}
}

func TestUsersAndRoles(t *testing.T) {
	r, ctx := setup(t)
	admin, err := r.FindUser(ctx, "admin")
	if err != nil || admin == nil || len(admin.Roles) != 3 || !*admin.Enabled {
		t.Fatalf("admin: %+v %v", admin, err)
	}
	if u, err := r.FindUser(ctx, "nobody"); u != nil || err != nil {
		t.Fatalf("nobody: %v %v", u, err)
	}
	if err := r.InsertUser(ctx, model.User{Username: "noenabled", Password: ptr("x")}); !isIntegrity(err) {
		t.Fatalf("nil enabled: want integrity violation, got %v", err)
	}
	enabled := true
	if err := r.InsertUser(ctx, model.User{Username: "jdoe", Password: ptr("x"), Enabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	if err := r.InsertRole(ctx, "jdoe", "ROLE_VET_ADMIN"); err != nil {
		t.Fatal(err)
	}
	if err := r.InsertRole(ctx, "jdoe", "ROLE_VET_ADMIN"); !isIntegrity(err) {
		t.Fatalf("duplicate role: want integrity violation, got %v", err)
	}
}

func ptr[T any](v T) *T { return &v }
