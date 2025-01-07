package database

import "fmt"

func GetPosts() ([]Post, error) {
	rows, err := DB.Query("SELECT id, post_title, post_content, created_at FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent, &post.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func GetPostById(post_id string) (Post, error) {
	rows, err := DB.Query("SELECT id, post_title, post_content, created_at FROM posts WHERE id = ?", post_id)
	if err != nil {
		return Post{}, err
	}
	defer rows.Close()

	if rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent, &post.CreatedAt); err != nil {
			return Post{}, err
		}
		return post, nil
	}

	return Post{}, fmt.Errorf("post not found")
}
