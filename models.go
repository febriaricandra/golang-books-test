package main

type Book struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	PublishedYear int    `json:"published_year"`
}

// Interface untuk abstraksi
type BookRepository interface {
	GetAll() []Book
	Create(book Book) error
	GetByID(id string) (*Book, error)
	Update(id string, book Book) error
	Delete(id string) error
}

// Implementasi konkret
type InMemoryBookRepository struct {
	books []Book
}

func NewInMemoryBookRepository() *InMemoryBookRepository {
	return &InMemoryBookRepository{
		books: []Book{
			{ID: "1", Title: "1984", Author: "George Orwell", PublishedYear: 1949},
			{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", PublishedYear: 1960},
			{ID: "3", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", PublishedYear: 1925},
		},
	}
}

func (r *InMemoryBookRepository) GetAll() []Book {
	return r.books
}

func (r *InMemoryBookRepository) Create(book Book) error {
	r.books = append(r.books, book)
	return nil
}

func (r *InMemoryBookRepository) GetByID(id string) (*Book, error) {
	for _, book := range r.books {
		if book.ID == id {
			return &book, nil
		}
	}
	return nil, nil
}

func (r *InMemoryBookRepository) Update(id string, updatedBook Book) error {
	for i, book := range r.books {
		if book.ID == id {
			r.books[i] = updatedBook
			return nil
		}
	}
	return nil
}

func (r *InMemoryBookRepository) Delete(id string) error {
	for i, book := range r.books {
		if book.ID == id {
			r.books = append(r.books[:i], r.books[i+1:]...)
			return nil
		}
	}
	return nil
}