package services

import (
	"reflect"
	"strings"
	"testing"
)

func mustParseFilters(t *testing.T, raw string) Filters {
	t.Helper()
	f, err := ParseFilters(raw)
	if err != nil {
		t.Fatalf("ParseFilters(%q) unexpected error: %v", raw, err)
	}
	return f
}

func requireFilterValue(t *testing.T, f Filters, key string, want any) {
	t.Helper()
	got, ok := f[key]
	if !ok {
		t.Fatalf("expected key %q to exist; filters=%#v", key, f)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %#v (%T), want %#v (%T)", key, got, got, want, want)
	}
}

func requireFilterAbsent(t *testing.T, f Filters, key string) {
	t.Helper()
	if got, ok := f[key]; ok {
		t.Fatalf("expected key %q to be absent, got %#v", key, got)
	}
}

func TestParseFiltersDefaults(t *testing.T) {
	f := mustParseFilters(t, "")
	requireFilterValue(t, f, "items", false)
	requireFilterValue(t, f, "limit", 20)

	for _, key := range []string{
		"pet_friendly", "eco_friendly", "cursor", "guests",
		"min_price", "max_price", "amenities", "property_type",
	} {
		requireFilterAbsent(t, f, key)
	}
}

func TestParseFiltersItems(t *testing.T) {
	tests := []struct {
		raw  string
		want bool
	}{
		{"items=0", false},
		{"items=false", false},
		{"items=1", true},
		{"items=true", true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			f := mustParseFilters(t, tt.raw)
			requireFilterValue(t, f, "items", tt.want)
			requireFilterValue(t, f, "limit", 20)
		})
	}
}

func TestParseFiltersLimit(t *testing.T) {
	tests := []struct {
		raw  string
		want int
	}{
		{"limit=1", 1},
		{"limit=5", 5},
		{"limit=20", 20},
		{"limit=100", 100},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			f := mustParseFilters(t, tt.raw)
			requireFilterValue(t, f, "limit", tt.want)
		})
	}
}

func TestParseFiltersOptionalBooleans(t *testing.T) {
	f := mustParseFilters(t, "pet_friendly=true&eco_friendly=false")
	requireFilterValue(t, f, "pet_friendly", true)
	requireFilterValue(t, f, "eco_friendly", false)
}

func TestParseFiltersGuests(t *testing.T) {
	for _, n := range []int{1, 2, 50} {
		raw := "guests=" + map[int]string{1: "1", 2: "2", 50: "50"}[n]
		f := mustParseFilters(t, raw)
		requireFilterValue(t, f, "guests", n)
	}
}

func TestParseFiltersPrices(t *testing.T) {
	f := mustParseFilters(t, "min_price=100&max_price=250.99")
	requireFilterValue(t, f, "min_price", "100")
	requireFilterValue(t, f, "max_price", "250.99")

	f = mustParseFilters(t, "min_price=.50&max_price=001.500")
	requireFilterValue(t, f, "min_price", ".50")
	requireFilterValue(t, f, "max_price", "001.500")
}

func TestParseFiltersAmenities(t *testing.T) {
	f := mustParseFilters(t, "amenities=10,27")
	requireFilterValue(t, f, "amenities", []int{10, 27})

	// Duplicate IDs are de-duplicated while preserving first occurrence order.
	f = mustParseFilters(t, "amenities=27,10,27,10")
	requireFilterValue(t, f, "amenities", []int{27, 10})
}

func TestParseFiltersPropertyTypes(t *testing.T) {
	f := mustParseFilters(t, "property_type=1-2-4-5")
	requireFilterValue(t, f, "property_type", []int{1, 2, 4, 5})

	f = mustParseFilters(t, "property_type=5-1-5")
	requireFilterValue(t, f, "property_type", []int{5, 1})
}

func TestParseFiltersCursor(t *testing.T) {
	f := mustParseFilters(t, "cursor=BC-57332")
	requireFilterValue(t, f, "cursor", "BC-57332")
}

func TestParseFiltersAllTogether(t *testing.T) {
	raw := "items=1&limit=20&pet_friendly=true&eco_friendly=true&guests=2&min_price=100&max_price=250&amenities=10%2C27&property_type=1-2-4-5&cursor=BC-57332"
	f := mustParseFilters(t, raw)

	requireFilterValue(t, f, "items", true)
	requireFilterValue(t, f, "limit", 20)
	requireFilterValue(t, f, "pet_friendly", true)
	requireFilterValue(t, f, "eco_friendly", true)
	requireFilterValue(t, f, "guests", 2)
	requireFilterValue(t, f, "min_price", "100")
	requireFilterValue(t, f, "max_price", "250")
	requireFilterValue(t, f, "amenities", []int{10, 27})
	requireFilterValue(t, f, "property_type", []int{1, 2, 4, 5})
	requireFilterValue(t, f, "cursor", "BC-57332")
}

func TestParseFiltersRejectsInvalidInputs(t *testing.T) {
	tooLongCursor := strings.Repeat("a", 101)

	tests := []struct {
		name string
		raw  string
	}{
		{"invalid items yes", "items=yes"},
		{"invalid items uppercase", "items=True"},
		{"invalid pet friendly numeric", "pet_friendly=1"},
		{"invalid eco friendly yes", "eco_friendly=yes"},
		{"limit zero", "limit=0"},
		{"limit negative", "limit=-1"},
		{"limit above max", "limit=101"},
		{"limit non numeric", "limit=abc"},
		{"guests zero", "guests=0"},
		{"guests above max", "guests=51"},
		{"guests non numeric", "guests=two"},
		{"negative min price", "min_price=-1"},
		{"negative max price", "max_price=-10"},
		{"invalid min price", "min_price=abc"},
		{"invalid max price", "max_price=1.2.3"},
		{"min exceeds max", "min_price=250.01&max_price=250"},
		{"empty amenities", "amenities="},
		{"amenity zero", "amenities=0"},
		{"amenity negative", "amenities=-1"},
		{"amenity non numeric", "amenities=10,abc"},
		{"empty property type", "property_type="},
		{"property type zero", "property_type=0"},
		{"property type non numeric", "property_type=1-x-4"},
		{"empty cursor", "cursor="},
		{"cursor too long", "cursor=" + tooLongCursor},
		{"unsupported parameter", "foo=bar"},
		{"duplicate items", "items=1&items=0"},
		{"duplicate limit", "limit=10&limit=20"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if f, err := ParseFilters(tt.raw); err == nil {
				t.Fatalf("ParseFilters(%q) expected error, got nil; filters=%#v", tt.raw, f)
			}
		})
	}
}

func TestParseFiltersRejectsMoreThan100IDs(t *testing.T) {
	amenities := make([]string, 101)
	types := make([]string, 101)
	for i := 1; i <= 101; i++ {
		amenities[i-1] = string(rune('0' + 0)) // overwritten below
		types[i-1] = string(rune('0' + 0))
	}
	// Build numeric IDs without adding another dependency to production code.
	for i := range amenities {
		n := i + 1
		amenities[i] = intString(n)
		types[i] = intString(n)
	}

	for _, raw := range []string{
		"amenities=" + strings.Join(amenities, ","),
		"property_type=" + strings.Join(types, "-"),
	} {
		if f, err := ParseFilters(raw); err == nil {
			t.Fatalf("expected maximum-100-IDs error for %q; filters=%#v", raw, f)
		}
	}
}

func intString(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
