package config

import "testing"

func lookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestDefaults(t *testing.T) {
	c, err := FromLookup(lookup(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "9977" || c.ContextPath != "/petclinic" || c.SecurityEnabled || !c.DBInit || c.DatabaseURL != defaultDatabaseURL {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := FromLookup(lookup(map[string]string{
		"PORT": "8080", "PETCLINIC_CONTEXT_PATH": "/api-root/", "PETCLINIC_SECURITY_ENABLE": "true",
		"PETCLINIC_DB_INIT": "false", "PETCLINIC_DATABASE_URL": "postgres://x",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.ContextPath != "/api-root" || !c.SecurityEnabled || c.DBInit || c.DatabaseURL != "postgres://x" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestRootContextPath(t *testing.T) {
	c, _ := FromLookup(lookup(map[string]string{"PETCLINIC_CONTEXT_PATH": "/"}))
	if c.ContextPath != "" {
		t.Fatalf("got %q", c.ContextPath)
	}
}

func TestInvalidBool(t *testing.T) {
	if _, err := FromLookup(lookup(map[string]string{"PETCLINIC_SECURITY_ENABLE": "maybe"})); err == nil {
		t.Fatal("expected error")
	}
}
