package database

import (
	"strings"
)

func GetPostCategory(post_id string) (map[string]string, error) {
	// Use a JOIN query to fetch the category names
	query := `
		SELECT c.post_category 
		FROM post_cat_relation pcr
		JOIN categories c ON pcr.category_id = c.id
		WHERE pcr.post_id = ?`

	rows, err := DB.Query(query, post_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Collect category names
	var categories []string
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Combine categories into a single string with '&' separator
	categoriesStr := strings.Join(categories, " & ")

	// Return the result as a map
	return map[string]string{"categories": categoriesStr}, nil
}
