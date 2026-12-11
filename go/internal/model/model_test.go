package model

import (
	"errors"
	"testing"
	"time"
)

func day(s string) *time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return &t
}

func TestSortVisitsNewestFirst(t *testing.T) {
	v := []Visit{{ID: 1, Date: day("2013-01-01")}, {ID: 2, Date: day("2013-01-04")}, {ID: 3, Date: day("2013-01-02")}}
	if err := SortVisits(v); err != nil {
		t.Fatal(err)
	}
	if v[0].ID != 2 || v[1].ID != 3 || v[2].ID != 1 {
		t.Fatalf("got %+v", v)
	}
}

func TestSortVisitsNullDate(t *testing.T) {
	if err := SortVisits([]Visit{{ID: 1}}); err != nil {
		t.Fatalf("single visit must not fail: %v", err)
	}
	err := SortVisits([]Visit{{ID: 1, Date: day("2013-01-01")}, {ID: 2}})
	if !errors.Is(err, ErrNullVisitDate) {
		t.Fatalf("want ErrNullVisitDate, got %v", err)
	}
}

func TestSortPetsCaseInsensitive(t *testing.T) {
	p := []Pet{{ID: 1, Name: "rosy"}, {ID: 2, Name: "Jewel"}, {ID: 3, Name: "basil"}, {ID: 4, Name: "Zed"}}
	SortPets(p)
	got := []string{p[0].Name, p[1].Name, p[2].Name, p[3].Name}
	want := []string{"basil", "Jewel", "rosy", "Zed"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestSortSpecialties(t *testing.T) {
	s := []Specialty{{ID: 2, Name: "surgery"}, {ID: 3, Name: "Dentistry"}, {ID: 1, Name: "radiology"}}
	SortSpecialties(s)
	if s[0].ID != 3 || s[1].ID != 1 || s[2].ID != 2 {
		t.Fatalf("got %+v", s)
	}
}

func TestCompareIgnoreCase(t *testing.T) {
	cases := []struct {
		a, b string
		sign int
	}{{"abc", "ABC", 0}, {"a", "b", -1}, {"B", "a", 1}, {"ab", "abc", -1}, {"Émile", "émile", 0}}
	for _, c := range cases {
		got := CompareIgnoreCase(c.a, c.b)
		if (got < 0 && c.sign >= 0) || (got > 0 && c.sign <= 0) || (got == 0 && c.sign != 0) {
			t.Errorf("CompareIgnoreCase(%q,%q)=%d want sign %d", c.a, c.b, got, c.sign)
		}
	}
}
