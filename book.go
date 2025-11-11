package main

import (
	"net/http"
	"encoding/json"
	"strings"
	
	"github.com/go-chi/chi/v5"
)

type BookHandler struct {
	repo BookRepository
}


func NewBookHandler(repo BookRepository) *BookHandler {
	return &BookHandler{
		repo: repo,
	}
}

func (bh *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	books := bh.repo.GetAll()
	writeJSONResponse(w, http.StatusOK, books)
}

func (bh *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book Book
	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	
	validationErrors := validateBook(book)
	if len(validationErrors) > 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid book data: "+strings.Join(validationErrors, ", "))
		return
	}
	
	err = bh.repo.Create(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	writeJSONResponse(w, http.StatusCreated, book)
}

func (bh *BookHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	book, err := bh.repo.GetByID(id)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	if book == nil {
		writeErrorResponse(w, http.StatusNotFound, "Book not found")
		return
	}

	writeJSONResponse(w, http.StatusOK, book)
}

func (bh *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var updatedBook Book
	err := json.NewDecoder(r.Body).Decode(&updatedBook)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	validationErrors := validateBook(updatedBook)
	if len(validationErrors) > 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid book data: "+strings.Join(validationErrors, ", "))
		return
	}

	err = bh.repo.Update(id, updatedBook)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedBook)
}
func (bh *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := bh.repo.Delete(id)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

