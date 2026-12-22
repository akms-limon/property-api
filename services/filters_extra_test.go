package services

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseFiltersDefaults(t *testing.T) {
	got, err := ParseFilters("")
	if err != nil {
		t.Fatal(err)
	}
	want := Filters{"items": false, "limit": 20}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestParseFiltersFullValidQuery(t *testing.T) {
	got, err := ParseFilters("items=1&limit=5&cursor=BC-101001&pet_friendly=false&eco_friendly=true&guests=8&min_price=100&max_price=250&amenities=10,27,10&property_type=1-2-4-5")
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string]any{"items": true, "limit": 5, "cursor": "BC-101001", "pet_friendly": false, "eco_friendly": true, "guests": 8, "min_price": "100", "max_price": "250"}
	for k, want := range checks {
		if !reflect.DeepEqual(got[k], want) {
			t.Errorf("%s=%#v want %#v", k, got[k], want)
		}
	}
	if !reflect.DeepEqual(got["amenities"], []int{10, 27}) {
		t.Errorf("amenities=%#v", got["amenities"])
	}
	if !reflect.DeepEqual(got["property_type"], []int{1, 2, 4, 5}) {
		t.Errorf("property_type=%#v", got["property_type"])
	}
}

func TestParseFiltersBoundaryValues(t *testing.T) {
	valid := []string{"limit=1", "limit=100", "guests=1", "guests=50", "min_price=0", "max_price=.5", "cursor=" + strings.Repeat("a", 100), "amenities=2147483647", "property_type=2147483647"}
	for _, q := range valid {
		if _, err := ParseFilters(q); err != nil {
			t.Errorf("valid %q rejected: %v", q, err)
		}
	}
}

func TestParseFiltersInvalidQueries(t *testing.T) {
	invalid := []string{
		"limit=0", "limit=101", "limit=x", "guests=0", "guests=51", "items=True", "items=2",
		"pet_friendly=1", "eco_friendly=0", "min_price=-1", "max_price=1e3", "min_price=2&max_price=1",
		"amenities=", "amenities=1,,2", "amenities=0", "property_type=1,2", "property_type=0",
		"cursor=", "cursor=" + strings.Repeat("a", 101), "foo=bar", "limit=1&limit=2",
	}
	for _, q := range invalid {
		if _, err := ParseFilters(q); err == nil {
			t.Errorf("invalid %q accepted", q)
		}
	}
}
