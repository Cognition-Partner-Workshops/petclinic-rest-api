// Package model holds the domain types (the Java JPA entities) and the ordering rules their getters apply.
package model

import (
	"errors"
	"sort"
	"time"
	"unicode"
	"unicode/utf8"
)

type PetType struct {
	ID   int
	Name string
}

type Specialty struct {
	ID   int
	Name string
}

type Visit struct {
	ID          int
	PetID       int
	Date        *time.Time
	Description string
}

type Pet struct {
	ID        int
	Name      string
	BirthDate *time.Time
	Type      PetType
	OwnerID   *int
	Visits    []Visit
}

type Owner struct {
	ID        int
	FirstName string
	LastName  string
	Address   string
	City      string
	Telephone string
	Pets      []Pet
}

type Vet struct {
	ID          int
	FirstName   string
	LastName    string
	Specialties []Specialty
}

type Role struct {
	Name string
}

type User struct {
	Username string
	Password *string
	Enabled  *bool
	Roles    []Role
}

// ErrNullVisitDate reproduces Java's Pet.getVisits(): Comparator.comparing(Visit::getDate) throws a
// NullPointerException as soon as two or more visits are sorted and one of them has no date.
var ErrNullVisitDate = errors.New("visit without a date cannot be sorted")

// SortVisits orders visits by date, newest first (Pet.getVisits()).
func SortVisits(visits []Visit) error {
	if len(visits) < 2 {
		return nil
	}
	for _, v := range visits {
		if v.Date == nil {
			return ErrNullVisitDate
		}
	}
	sort.SliceStable(visits, func(i, j int) bool {
		if !visits[i].Date.Equal(*visits[j].Date) {
			return visits[i].Date.After(*visits[j].Date)
		}
		return visits[i].ID < visits[j].ID
	})
	return nil
}

// SortPets orders pets by name, case-insensitively (Owner.getPets()).
func SortPets(pets []Pet) {
	sort.SliceStable(pets, func(i, j int) bool {
		if c := CompareIgnoreCase(pets[i].Name, pets[j].Name); c != 0 {
			return c < 0
		}
		return pets[i].ID < pets[j].ID
	})
}

// SortSpecialties orders specialties by name, case-insensitively (Vet.getSpecialties()).
func SortSpecialties(specs []Specialty) {
	sort.SliceStable(specs, func(i, j int) bool {
		if c := CompareIgnoreCase(specs[i].Name, specs[j].Name); c != 0 {
			return c < 0
		}
		return specs[i].ID < specs[j].ID
	})
}

// CompareIgnoreCase mirrors java.lang.String.CASE_INSENSITIVE_ORDER: compare rune by rune after
// upper-casing then lower-casing each rune.
func CompareIgnoreCase(a, b string) int {
	for a != "" && b != "" {
		ra, na := utf8.DecodeRuneInString(a)
		rb, nb := utf8.DecodeRuneInString(b)
		a, b = a[na:], b[nb:]
		if ra == rb {
			continue
		}
		ra, rb = unicode.ToUpper(ra), unicode.ToUpper(rb)
		if ra == rb {
			continue
		}
		ra, rb = unicode.ToLower(ra), unicode.ToLower(rb)
		if ra != rb {
			return int(ra) - int(rb)
		}
	}
	return len(a) - len(b)
}
