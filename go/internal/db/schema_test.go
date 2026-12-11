package db

import (
	"os"
	"testing"
)

func TestEmbeddedSQLMatchesJava(t *testing.T) {
	for name, embedded := range map[string]string{"schema.sql": SchemaSQL, "data.sql": DataSQL} {
		java, err := os.ReadFile("../../../src/main/resources/db/postgres/" + name)
		if err != nil {
			t.Fatalf("read Java %s: %v", name, err)
		}
		if string(java) != embedded {
			t.Errorf("%s differs from the Java copy; run `go generate ./internal/db`", name)
		}
	}
}
