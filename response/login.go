package response

type Login struct {
	Success      bool   `json:"success"`
	IsLoggedIn   bool   `json:"message"`
	ErrorMessage string `json:"error_message"`
}
