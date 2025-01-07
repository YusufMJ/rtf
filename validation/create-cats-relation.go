package validation

import (
	"fmt"
	"strconv"

	"rtf/database"
)

func IsValidCategories(cats []string) bool {
	if len(cats) == 0 {
		return false
	}
	datCats, err := database.GetCategories()
	if err != nil {
		fmt.Println("error", err.Error())
		return false
	}

	for _, cat := range cats {
		found := false
		for _, datCat := range datCats {
			if cat == strconv.Itoa(datCat.ID) {
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("Category '%s' does not exist in the database.\n", cat)
			return false
		}
	}

	return true
}
