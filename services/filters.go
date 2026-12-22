package services

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Optional booleans remain absent unless explicitly provided.
type Filters map[string]any

var decimal = regexp.MustCompile(`^([0-9]+([.][0-9]+)?|[.][0-9]+)$`)

func priceParts(s string) (string, string) {
	a, b, _ := strings.Cut(s, ".")
	return strings.TrimLeft(a, "0"), strings.TrimRight(b, "0")
}
func greater(a, b string) bool {
	x, y := priceParts(a)
	u, v := priceParts(b)
	if len(x) != len(u) {
		return len(x) > len(u)
	}
	if x != u {
		return x > u
	}
	return y > v
}
func positive(s string, max int) (int, error) {
	n, err := strconv.ParseUint(s, 10, 31)
	if err != nil || n < 1 || int(n) > max {
		return 0, fmt.Errorf("expected integer 1..%d", max)
	}
	return int(n), nil
}

func ParseFilters(raw string) (Filters, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid query encoding")
	}
	f := Filters{"items": false, "limit": 20}
	for k, vs := range q {
		if len(vs) != 1 {
			return nil, fmt.Errorf("duplicate query parameter")
		}
		v := vs[0]
		switch k {
		case "items":
			switch v {
			case "1", "true":
				f[k] = true
			case "0", "false":
				f[k] = false
			default:
				return nil, fmt.Errorf("items must be 0, 1, false or true")
			}
		case "pet_friendly", "eco_friendly":
			if v != "true" && v != "false" {
				return nil, fmt.Errorf("%s must be true or false", k)
			}
			f[k] = v == "true"
		case "cursor":
			if len(v) == 0 || len(v) > 100 || !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
				return nil, fmt.Errorf("invalid cursor (1-100 bytes)")
			}
			f[k] = v
		case "limit", "guests":
			max := 100
			if k == "guests" {
				max = 50
			}
			n, e := positive(v, max)
			if e != nil {
				return nil, fmt.Errorf("%s: %w", k, e)
			}
			f[k] = n
		case "min_price", "max_price":
			if !decimal.MatchString(v) {
				return nil, fmt.Errorf("%s must be a non-negative decimal", k)
			}
			f[k] = v
		case "amenities", "property_type":
			sep := ","
			if k == "property_type" {
				sep = "-"
			}
			parts := strings.Split(v, sep)
			if len(parts) > 100 {
				return nil, fmt.Errorf("%s: maximum 100 IDs", k)
			}
			ids := []int{}
			seen := map[int]bool{}
			for _, part := range parts {
				n, e := positive(part, 2147483647)
				if e != nil {
					return nil, fmt.Errorf("invalid %s IDs", k)
				}
				if !seen[n] {
					ids = append(ids, n)
					seen[n] = true
				}
			}
			f[k] = ids
		default:
			return nil, fmt.Errorf("unsupported query parameter")
		}
	}
	if q.Has("min_price") && q.Has("max_price") && greater(q.Get("min_price"), q.Get("max_price")) {
		return nil, fmt.Errorf("min_price exceeds max_price")
	}
	return f, nil
}