package validation

// 1-50 characters, only letters, numbers and space are valid
func IsValidMessage(message string) bool {
	if len(message) < 1 || len(message) > 50 {
		return false
	}
	for _, char := range message {
		if char >= 'a' && char <= 'z' {
			continue
		}
		if char >= 'A' && char <= 'Z' {
			continue
		}
		if char >= '0' && char <= '9' {
			continue
		}
		if char == ' ' {
			continue
		}
		return false
	}
	return true

}
