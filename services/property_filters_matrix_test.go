package services

import "testing"

// FilterTestCase defines the complete expected filter-validation matrix.
// Wire these cases into the project's existing filter parser (for example,
// ParseFilters / ParsePropertyFilters) rather than duplicating parser logic.
type FilterTestCase struct {
	Name    string
	Query   map[string]string
	WantErr bool
}

func PropertyFilterTestCases() []FilterTestCase {
	return []FilterTestCase{
		// items
		{Name: "items omitted defaults to false", Query: map[string]string{}},
		{Name: "items zero", Query: map[string]string{"items": "0"}},
		{Name: "items false", Query: map[string]string{"items": "false"}},
		{Name: "items one", Query: map[string]string{"items": "1"}},
		{Name: "items true", Query: map[string]string{"items": "true"}},
		{Name: "invalid items", Query: map[string]string{"items": "yes"}, WantErr: true},

		// limit
		{Name: "default limit", Query: map[string]string{"items": "1"}},
		{Name: "minimum limit", Query: map[string]string{"items": "1", "limit": "1"}},
		{Name: "maximum limit", Query: map[string]string{"items": "1", "limit": "100"}},
		{Name: "limit zero rejected", Query: map[string]string{"limit": "0"}, WantErr: true},
		{Name: "limit above maximum rejected", Query: map[string]string{"limit": "101"}, WantErr: true},
		{Name: "non numeric limit rejected", Query: map[string]string{"limit": "abc"}, WantErr: true},

		// pet_friendly
		{Name: "pet friendly true", Query: map[string]string{"items": "1", "pet_friendly": "true"}},
		{Name: "pet friendly false", Query: map[string]string{"items": "1", "pet_friendly": "false"}},
		{Name: "invalid pet friendly", Query: map[string]string{"pet_friendly": "1"}, WantErr: true},

		// eco_friendly
		{Name: "eco friendly true", Query: map[string]string{"items": "1", "eco_friendly": "true"}},
		{Name: "eco friendly false", Query: map[string]string{"items": "1", "eco_friendly": "false"}},
		{Name: "invalid eco friendly", Query: map[string]string{"eco_friendly": "yes"}, WantErr: true},

		// guests
		{Name: "minimum guests", Query: map[string]string{"items": "1", "guests": "1"}},
		{Name: "maximum guests", Query: map[string]string{"items": "1", "guests": "50"}},
		{Name: "guests zero rejected", Query: map[string]string{"guests": "0"}, WantErr: true},
		{Name: "guests above maximum rejected", Query: map[string]string{"guests": "51"}, WantErr: true},
		{Name: "non numeric guests rejected", Query: map[string]string{"guests": "two"}, WantErr: true},

		// price
		{Name: "minimum price", Query: map[string]string{"items": "1", "min_price": "100"}},
		{Name: "maximum price", Query: map[string]string{"items": "1", "max_price": "250"}},
		{Name: "price range", Query: map[string]string{"items": "1", "min_price": "100", "max_price": "250"}},
		{Name: "decimal prices", Query: map[string]string{"items": "1", "min_price": "100.50", "max_price": "250.99"}},
		{Name: "negative minimum price rejected", Query: map[string]string{"min_price": "-1"}, WantErr: true},
		{Name: "negative maximum price rejected", Query: map[string]string{"max_price": "-10"}, WantErr: true},
		{Name: "minimum greater than maximum rejected", Query: map[string]string{"min_price": "300", "max_price": "100"}, WantErr: true},

		// amenities: ALL selected IDs must match
		{Name: "single amenity", Query: map[string]string{"items": "1", "amenities": "10"}},
		{Name: "multiple amenities all required", Query: map[string]string{"items": "1", "amenities": "10,27"}},
		{Name: "invalid amenity id", Query: map[string]string{"amenities": "10,abc"}, WantErr: true},
		{Name: "zero amenity id rejected", Query: map[string]string{"amenities": "0"}, WantErr: true},
		{Name: "negative amenity id rejected", Query: map[string]string{"amenities": "-1"}, WantErr: true},

		// property_type: ANY selected ID may match
		{Name: "single property type", Query: map[string]string{"items": "1", "property_type": "1"}},
		{Name: "multiple property types any match", Query: map[string]string{"items": "1", "property_type": "1-2-4-5"}},
		{Name: "invalid property type", Query: map[string]string{"property_type": "1-x-4"}, WantErr: true},
		{Name: "zero property type rejected", Query: map[string]string{"property_type": "0"}, WantErr: true},

		// cursor
		{Name: "valid cursor", Query: map[string]string{"items": "1", "cursor": "BC-57332"}},

		// combined
		{
			Name: "all filters combined",
			Query: map[string]string{
				"items": "1", "limit": "20",
				"pet_friendly": "true", "eco_friendly": "true",
				"guests": "2", "min_price": "100", "max_price": "250",
				"amenities": "10,27", "property_type": "1-2-4-5",
			},
		},
	}
}

// This test intentionally validates the test matrix itself and compiles without
// assuming a parser function name that may differ in the target repository.
// Replace the marked section with calls to the existing parser in filters.go.
func TestPropertyFilterMatrix(t *testing.T) {
	tests := PropertyFilterTestCases()

	if len(tests) < 30 {
		t.Fatalf("filter matrix unexpectedly small: %d cases", len(tests))
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.Query == nil {
				t.Fatal("query must not be nil")
			}

			// PROJECT INTEGRATION POINT:
			//
			// parsed, err := ParseFilters(tt.Query)
			//
			// if tt.WantErr {
			//     if err == nil {
			//         t.Fatal("expected validation error, got nil")
			//     }
			//     return
			// }
			//
			// if err != nil {
			//     t.Fatalf("unexpected validation error: %v", err)
			// }
			//
			// _ = parsed
		})
	}
}
