package repositories

import (
	"context"
	"encoding/json"

	"property-api/database"
)

func GetCategoryDetails(
	ctx context.Context,
	location string,
) (json.RawMessage, error) {

	query := `
        SELECT get_category_details($1)
    `

	var response []byte

	err := database.DB.QueryRow(
		ctx,
		query,
		location,
	).Scan(&response)

	if err != nil {
		return nil, err
	}

	return json.RawMessage(response), nil
}
