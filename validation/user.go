package validation

import (
	"regexp"
	"strconv"
	"strings"
)

//this will hold the validation restriction of the input

// 1-20 characters, only letters, numbers and underscore are valid
func IsValidNickname(nickname string) bool {
	if len(nickname) < 1 || len(nickname) > 20 {
		return false
	}
	for _, char := range nickname {
		if !ValidNicknameCharacters(char) {
			return false
		}
	}
	return true
}

func ValidNicknameCharacters(char rune) bool {
	return ('a' <= char && char <= 'z') ||
		('A' <= char && char <= 'Z') ||
		('0' <= char && char <= '9') ||
		char == '_'
}

// 3-50 characters, only letters are valid
func IsValidName(name string) bool {
	if len(name) < 3 || len(name) > 50 {
		return false
	}
	for _, char := range name {
		if !ValidNameCharacters(char) {
			return false
		}
	}
	return true
}

func ValidNameCharacters(char rune) bool {
	return ('a' <= char && char <= 'z') ||
		('A' <= char && char <= 'Z')
}

func IsValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(pattern).MatchString(email)
}

func IsValidAge(age string) bool {
	ageInt, err := strconv.Atoi(age)
	return err == nil && ageInt >= 12 && ageInt <= 120
}

func IsValidGender(gender string) bool {
	return gender == "male" || gender == "female" || gender == "other"
}

func IsValidPassword(password string) bool {
	// 8-20 length, must contain at least one capital letter, one small, one number and one special character
	if len(password) < 8 || len(password) > 20 {
		return false
	}

	// Initialize flags for character types
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	// Check each character in the password
	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasNumber = true
		case strings.ContainsRune("#?!@$%^&*-", char):
			hasSpecial = true
		default:
			return false
		}
	}

	// Return true if all conditions are met
	return hasUpper && hasLower && hasNumber && hasSpecial
}
