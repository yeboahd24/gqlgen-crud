package validation

import (
	"fmt"
	"strings"
	"time"
)

type BookInput struct {
	Title         string
	Author        string
	PublishedYear int
}

func ValidateBookInput(input BookInput) error {
	var errors []string

	// Validate Title
	title := strings.TrimSpace(input.Title)
	if title == "" {
		errors = append(errors, "title cannot be empty")
	}
	if len(title) > 255 {
		errors = append(errors, "title must be less than 255 characters")
	}
	if len(title) < 1 {
		errors = append(errors, "title must be at least 1 character")
	}

	// Validate Author
	author := strings.TrimSpace(input.Author)
	if author == "" {
		errors = append(errors, "author cannot be empty")
	}
	if len(author) > 255 {
		errors = append(errors, "author must be less than 255 characters")
	}
	if len(author) < 2 {
		errors = append(errors, "author must be at least 2 characters")
	}

	// Validate Published Year
	currentYear := time.Now().Year()
	if input.PublishedYear < 1000 {
		errors = append(errors, "published year must be at least 1000")
	}
	if input.PublishedYear > currentYear+1 {
		errors = append(errors, fmt.Sprintf("published year cannot be more than %d", currentYear+1))
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

func ValidateID(id string) error {
	if id == "" || id == "0" {
		return fmt.Errorf("invalid id: must be a positive integer")
	}
	return nil
}

func SanitizeString(s string) string {
	s = strings.TrimSpace(s)
	words := strings.Fields(s)
	return strings.Join(words, " ")
}
