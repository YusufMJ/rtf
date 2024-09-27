package response

type CreatePost struct {
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message"`
}
