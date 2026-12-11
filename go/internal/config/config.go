// Package config replaces Spring's application*.properties and profiles with environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port            string // server.port
	ContextPath     string // server.servlet.context-path
	DatabaseURL     string // spring.datasource.url / username / password
	SecurityEnabled bool   // petclinic.security.enable
	DBInit          bool   // spring.sql.init.mode=always
	LogLevel        string
}

const defaultDatabaseURL = "postgres://petclinic:petclinic@localhost:5432/petclinic?sslmode=disable"

func Load() (Config, error) {
	return FromLookup(os.LookupEnv)
}

func FromLookup(lookup func(string) (string, bool)) (Config, error) {
	get := func(key, def string) string {
		if v, ok := lookup(key); ok && v != "" {
			return v
		}
		return def
	}
	security, err := strconv.ParseBool(get("PETCLINIC_SECURITY_ENABLE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("PETCLINIC_SECURITY_ENABLE: %w", err)
	}
	dbInit, err := strconv.ParseBool(get("PETCLINIC_DB_INIT", "true"))
	if err != nil {
		return Config{}, fmt.Errorf("PETCLINIC_DB_INIT: %w", err)
	}
	contextPath := "/" + strings.Trim(get("PETCLINIC_CONTEXT_PATH", "/petclinic"), "/")
	if contextPath == "/" {
		contextPath = ""
	}
	return Config{
		Port:            get("PORT", "9977"),
		ContextPath:     contextPath,
		DatabaseURL:     get("PETCLINIC_DATABASE_URL", defaultDatabaseURL),
		SecurityEnabled: security,
		DBInit:          dbInit,
		LogLevel:        get("PETCLINIC_LOG_LEVEL", "info"),
	}, nil
}
