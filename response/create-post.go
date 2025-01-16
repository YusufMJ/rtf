package response

type CreatePost struct {
	Success      bool   `json:"success"`
	PostId       int    `json:"post_id"`
	ErrorMessage string `json:"error_message"`
}
