package db

import (
	"context"
	_ "embed"
	"fmt"
)

// The scripts are byte-identical copies of the Java application's PostgreSQL scripts
// (src/main/resources/db/postgres). TestEmbeddedSQLMatchesJava fails if they drift; refresh with `go generate`.
//
//go:generate cp ../../../src/main/resources/db/postgres/schema.sql ../../../src/main/resources/db/postgres/data.sql sql/

//go:embed sql/schema.sql
var SchemaSQL string

//go:embed sql/data.sql
var DataSQL string

// initLockKey serialises schema initialisation when several instances (Java or Go) start at once.
const initLockKey = 0x70657463

// Init runs the schema and seed scripts, like Spring's spring.sql.init.mode=always. Both scripts are idempotent.
func Init(ctx context.Context, b TxBeginner) error {
	return InTx(ctx, b, func(q Querier) error {
		if _, err := q.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", initLockKey); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, SchemaSQL); err != nil {
			return fmt.Errorf("schema.sql: %w", err)
		}
		if _, err := q.Exec(ctx, DataSQL); err != nil {
			return fmt.Errorf("data.sql: %w", err)
		}
		return nil
	})
}
