package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db/dbtest"
)

func TestInitIsIdempotentAndSeeds(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	if err := db.Init(ctx, pool); err != nil { // second run, like a Java restart
		t.Fatalf("second init: %v", err)
	}
	counts := map[string]int{"owners": 10, "pets": 13, "visits": 4, "vets": 6, "specialties": 3, "types": 6, "users": 1, "roles": 3}
	for table, want := range counts {
		var got int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %d rows, want %d", table, got, want)
		}
	}
}

func TestInTxRollsBackOnError(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	boom := errors.New("boom")
	err := db.InTx(ctx, pool, func(q db.Querier) error {
		if _, err := q.Exec(ctx, "DELETE FROM visits"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM visits").Scan(&n)
	if n != 4 {
		t.Fatalf("rollback failed: %d visits", n)
	}
}

func TestClassifyIntegrityViolation(t *testing.T) {
	pool := dbtest.New(t)
	_, err := pool.Exec(context.Background(), "INSERT INTO visits (pet_id, description) VALUES (999, 'x')")
	var iv *db.IntegrityViolation
	if !errors.As(db.Classify(err), &iv) {
		t.Fatalf("want IntegrityViolation, got %v", err)
	}
	if other := errors.New("x"); db.Classify(other) != other {
		t.Fatal("non-pg errors must pass through")
	}
}
