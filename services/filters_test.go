package services

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseFilters(t *testing.T) {
	for _, q := range []string{"items=True", "guests=0", "guests=51", "limit=0", "limit=101", "min_price=-1", "min_price=100.001&max_price=100", "amenities=0", "amenities=1,,2", "property_type=1,2", "property_type=2147483648", "amenities=" + strings.Repeat("2,", 100) + "1", "cursor=" + strings.Repeat("é", 51), "eco_friendly=1", "pet_friendly=False", "limit=1&limit=2", "cursor=%00", "items=%xy"} {
		if _, e := ParseFilters(q); e == nil {
			t.Errorf("accepted %s", q)
		}
	}
	f, e := ParseFilters("")
	if e != nil || f["items"] != false || f["limit"] != 20 {
		t.Fatal(f, e)
	}
	for _, q := range []string{"items=0", "items=false", "items=1&guests=2&limit=20&pet_friendly=true&eco_friendly=true&min_price=100&max_price=250&amenities=10,27&property_type=1-2-4-5", "items=true&limit=100&guests=50&min_price=0.50&max_price=.5&cursor=BC-1", "property_type=2147483647&amenities=" + strings.Repeat("1,", 99) + "2"} {
		if _, e := ParseFilters(q); e != nil {
			t.Fatal(q, e)
		}
	}
	f, e = ParseFilters("items=true&pet_friendly=false&amenities=27,10,27&property_type=1-2-4-5")
	if e != nil || f["pet_friendly"] != false || f["items"] != true || !reflect.DeepEqual(f["amenities"], []int{27, 10}) || !reflect.DeepEqual(f["property_type"], []int{1, 2, 4, 5}) {
		t.Fatal(f, e)
	}
}
