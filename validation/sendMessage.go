package validation

// 1-20 characters, only letters, numbers and space are valid
func IsValidMessage(nickname string) bool {
	if len(nickname) < 1 || len(nickname) > 20 {
		return false
	}
	for _, char := range nickname {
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
