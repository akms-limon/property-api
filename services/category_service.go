package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"property-api/repositories"
)

var ErrInvalidLocation = errors.New("invalid location")
var ErrLocationNotFound = errors.New("location not found")

// repositoryGetCategoryDetails is a test seam; production uses the real repository.
var repositoryGetCategoryDetails = repositories.GetCategoryDetails

func GetCategoryDetails(
	ctx context.Context,
	location string,
	filters map[string]any,
) (json.RawMessage, error) {

	location = strings.TrimSpace(location)

	if location == "" {
		return nil, ErrInvalidLocation
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		15*time.Second,
	)
	defer cancel()

	response, err := repositoryGetCategoryDetails(
		ctx,
		location,
		filters,
	)

	if err != nil {
		return nil, err
	}

	if len(response) == 0 || string(response) == "null" {
		return nil, ErrLocationNotFound
	}

	return response, nil
}
