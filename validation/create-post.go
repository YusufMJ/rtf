package validation

import (
	"strings"
)

// 1-20 characters, only letters, numbers, spaces, and punctuation are valid and cannot be only whitespace
func IsValidPostTitle(title string) bool {
	if len(title) < 1 || len(title) > 20 || strings.TrimSpace(title) == "" {
		return false
	}
	for _, char := range title {
		if !ValidPostTitleCharacters(char) {
			return false
		}
	}
	return true
}

func ValidPostTitleCharacters(char rune) bool {
	return ('a' <= char && char <= 'z') ||
		('A' <= char && char <= 'Z') ||
		('0' <= char && char <= '9') ||
		strings.ContainsRune(" .,!?", char)
}

// 1-500 characters, can contain ASCII characters (including new lines) and cannot be only whitespace
func IsValidPostContent(content string) bool {
	content = strings.ReplaceAll(content, "\r", "")
	if len(content) < 1 || len(content) > 500 {
		return false
	}
	for _, char := range content {
		if (char < 32 || char > 126) && char != 10 {
			return false
		}
	}
	return len(strings.Fields(content)) != 0
}
