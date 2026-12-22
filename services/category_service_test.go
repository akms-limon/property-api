package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func withRepositoryStub(t *testing.T, fn func(context.Context, string, map[string]any) (json.RawMessage, error)) {
	t.Helper()
	old := repositoryGetCategoryDetails
	repositoryGetCategoryDetails = fn
	t.Cleanup(func() { repositoryGetCategoryDetails = old })
}

func TestGetCategoryDetailsRejectsBlankLocation(t *testing.T) {
	called := false
	withRepositoryStub(t, func(context.Context, string, map[string]any) (json.RawMessage, error) {
		called = true
		return nil, nil
	})
	_, err := GetCategoryDetails(context.Background(), "   ", nil)
	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("got %v, want ErrInvalidLocation", err)
	}
	if called {
		t.Fatal("repository must not be called for blank location")
	}
}

func TestGetCategoryDetailsTrimsLocationAndReturnsData(t *testing.T) {
	withRepositoryStub(t, func(_ context.Context, location string, filters map[string]any) (json.RawMessage, error) {
		if location != "usa:california" {
			t.Fatalf("location not trimmed: %q", location)
		}
		if filters["items"] != true {
			t.Fatalf("filters not forwarded: %#v", filters)
		}
		return json.RawMessage(`{"Result":{"Count":1}}`), nil
	})
	got, err := GetCategoryDetails(context.Background(), "  usa:california  ", map[string]any{"items": true})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"Result":{"Count":1}}` {
		t.Fatalf("unexpected response: %s", got)
	}
}

func TestGetCategoryDetailsNotFoundForEmptyOrNull(t *testing.T) {
	for _, raw := range []json.RawMessage{nil, json.RawMessage{}, json.RawMessage("null")} {
		t.Run(string(raw), func(t *testing.T) {
			withRepositoryStub(t, func(context.Context, string, map[string]any) (json.RawMessage, error) { return raw, nil })
			_, err := GetCategoryDetails(context.Background(), "usa", nil)
			if !errors.Is(err, ErrLocationNotFound) {
				t.Fatalf("got %v, want ErrLocationNotFound", err)
			}
		})
	}
}

func TestGetCategoryDetailsPropagatesRepositoryError(t *testing.T) {
	want := errors.New("db failed")
	withRepositoryStub(t, func(context.Context, string, map[string]any) (json.RawMessage, error) { return nil, want })
	_, err := GetCategoryDetails(context.Background(), "usa", nil)
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}
