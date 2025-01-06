package database

func GetCategories() ([]Category, error) {
	rows, err := DB.Query("SELECT id, post_category FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.PostCategory); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}
