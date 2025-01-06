package database

import (
	"strings"
)

func GetPostCategory(post_id string) (map[string]string, error) {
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

	categoriesStr := strings.Join(categories, " & ")

	return map[string]string{"categories": categoriesStr}, nil
}
