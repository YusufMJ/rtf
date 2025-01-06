package database

import "fmt"

func InsertCategory(post_id int, post_category_ids []string) {
    // Correct SQL for the post_cat_relation table
    insertCatSQL := `INSERT INTO post_cat_relation(post_id, category_id) VALUES (?, ?)`
    statement, err := DB.Prepare(insertCatSQL)
    if err != nil {
        fmt.Println("Error preparing statement:", err.Error())
        return
    }
    defer statement.Close()

    // Loop through the category IDs and insert each relationship
    for _, category_id := range post_category_ids {
        _, err = statement.Exec(post_id, category_id)
        if err != nil {
            fmt.Printf("Error inserting post-category relation (post_id: %d, category_id: %s): %s\n", post_id, category_id, err.Error())
        } else {
            fmt.Printf("Inserted relation: post_id=%d, category_id=%s\n", post_id, category_id)
        }
    }
}
