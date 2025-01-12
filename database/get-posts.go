package database

import "fmt"

func GetPosts() ([]Post, error) {
	rows, err := DB.Query(
		`SELECT p.id, p.post_title, p.post_content, p.created_at, u.nick
	FROM posts p
	JOIN users u ON p.user_id = u.id
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent, &post.CreatedAt, &post.Username); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func GetPostById(post_id string) (Post, error) {
	rows, err := DB.Query(`
        SELECT p.id, p.post_title, p.post_content, p.created_at, u.nick
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ?`, post_id)
	if err != nil {
		return Post{}, err
	}
	defer rows.Close()

	if rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent, &post.CreatedAt, &post.Username); err != nil {
			return Post{}, err
		}

		return post, nil
	}

	return Post{}, fmt.Errorf("post not found")
}
