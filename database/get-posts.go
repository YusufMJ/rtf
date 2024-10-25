package database

func GetPosts() ([]Post, error) {
	rows, err := DB.Query("SELECT id, post_title, post_content FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}
