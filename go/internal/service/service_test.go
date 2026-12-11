package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db/dbtest"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/service"
)

func title(err error) string {
	var f *apperr.Failure
	if errors.As(err, &f) {
		return f.Title
	}
	return ""
}

func isIntegrity(err error) bool {
	var iv *db.IntegrityViolation
	return errors.As(err, &iv)
}

func TestDeleteOwnerCascadesToPetType(t *testing.T) {
	ctx := context.Background()
	c := service.NewClinic(dbtest.New(t))
	// Owner 2 has one hamster, the only pet of type 6: owner, pet, visits and the type all go.
	if err := c.DeleteOwner(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FindPetType(ctx, 6); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("pet type 6 should be gone, got %v", err)
	}
	// Owner 6's cats share type 1 with other owners' pets: the cascade hits a foreign key.
	if err := c.DeleteOwner(ctx, 6); !isIntegrity(err) {
		t.Fatalf("want integrity violation, got %v", err)
	}
	if _, err := c.FindOwner(ctx, 6); err != nil {
		t.Fatal("failed delete must roll back")
	}
	if err := c.DeleteOwner(ctx, 999); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestEntityValidationTitles(t *testing.T) {
	ctx := context.Background()
	c := service.NewClinic(dbtest.New(t))
	o := model.Owner{FirstName: "A", LastName: "B", Address: "c", City: "d", Telephone: "12345"}
	if err := c.AddOwner(ctx, &o); title(err) != "ConstraintViolationException" {
		t.Fatalf("insert: %v", err)
	}
	if _, err := c.UpdateOwner(ctx, 1, o); title(err) != "TransactionSystemException" {
		t.Fatalf("update: %v", err)
	}
	if _, err := c.AddPetToOwner(ctx, 1, model.Pet{Name: "", Type: model.PetType{ID: 1}}); title(err) != "ConstraintViolationException" {
		t.Fatalf("pet insert: %v", err)
	}
}

func TestMergeSemantics(t *testing.T) {
	ctx := context.Background()
	c := service.NewClinic(dbtest.New(t))
	id := 999
	if _, err := c.SaveSpecialty(ctx, &id, model.Specialty{Name: "x"}); title(err) != "ObjectOptimisticLockingFailureException" {
		t.Fatal(err)
	}
	one := 1
	if _, err := c.SaveVisit(ctx, &one, model.Visit{PetID: 999, Description: "x"}); title(err) != "ObjectRetrievalFailureException" {
		t.Fatal(err)
	}
	three := 3
	v, err := c.SaveVet(ctx, &three, model.Vet{FirstName: "New", LastName: "Name", Specialties: []model.Specialty{{Name: "surgery"}, {Name: "unknown"}}})
	if err != nil || len(v.Specialties) != 1 || v.Specialties[0].Name != "surgery" {
		t.Fatalf("vet merge: %+v %v", v, err)
	}
}

func TestUsers(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	u := service.NewUsers(pool)
	if roles, ok, err := u.Authenticate(ctx, "admin", "admin"); !ok || err != nil || len(roles) != 3 {
		t.Fatalf("admin: %v %v %v", roles, ok, err)
	}
	enabled, pw := true, "plain"
	saved, err := u.AddUser(ctx, model.User{Username: "jo", Password: &pw, Enabled: &enabled, Roles: []model.Role{{Name: "VET_ADMIN"}}})
	if err != nil || saved.Roles[0].Name != "ROLE_VET_ADMIN" {
		t.Fatalf("add: %+v %v", saved, err)
	}
	if _, ok, _ := u.Authenticate(ctx, "jo", "plain"); ok {
		t.Fatal("plaintext passwords must not authenticate (Java stores them unhashed and BCrypt rejects them)")
	}
	long := "abcdefghijklmnopqrstu"
	if _, err := u.AddUser(ctx, model.User{Username: long, Password: &pw, Enabled: &enabled, Roles: []model.Role{{Name: "X"}}}); !isIntegrity(err) {
		t.Fatalf("username longer than the column: %v", err)
	}
}
