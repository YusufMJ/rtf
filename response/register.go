package response

type Register struct {
	Success      bool     `json:"success"`
	Nicks        []string `json:"nicks"`
	ErrorMessage string   `json:"error_message"`
}
