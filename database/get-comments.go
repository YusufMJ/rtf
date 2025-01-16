package database

func GetComments(post_id string) ([]Comment, error) {
	rows, err := DB.Query(`SELECT 
			comments.id, 
			comments.post_comment,
			users.nick,
			comments.created_at
		FROM 
			comments 
		JOIN 
			users 
		ON 
			comments.user_id = users.id 
		WHERE 
			comments.post_id = ?`, post_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		if err := rows.Scan(&comment.ID, &comment.PostComment, &comment.UserName, &comment.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}
