package repositories

import (
	"context"
	"encoding/json"

	"property-api/database"
)

func GetCategoryDetails(
	ctx context.Context,
	location string,
	filters map[string]any,
) (json.RawMessage, error) {

	query := `
        SELECT get_category_details_filtered($1::text, $2::jsonb)
    `

	filterJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, err
	}

	var response []byte

	err = database.DB.QueryRow(
		ctx,
		query,
		location,
		string(filterJSON),
	).Scan(&response)

	if err != nil {
		return nil, err
	}

	return json.RawMessage(response), nil
}
