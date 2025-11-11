
package main

import (
	"strings"
)

func validateBook(book Book) []string {
	var errors []string
	
	if strings.TrimSpace(book.ID) == "" {
		errors = append(errors, "ID is required")
	}
	
	if strings.TrimSpace(book.Title) == "" {
		errors = append(errors, "Title is required")
	}
	
	if strings.TrimSpace(book.Author) == "" {
		errors = append(errors, "Author is required")
	}
	
	if book.PublishedYear <= 0 {
		errors = append(errors, "Published year must be a positive number")
	}
	

	currentYear := 2025
	if book.PublishedYear > currentYear {
		errors = append(errors, "Published year cannot be in the future")
	}
	
	return errors
}

