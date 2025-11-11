package main


import (
	"net/http"

	"github.com/go-chi/chi/v5"
)


func main() {
	r := setupServer()
	http.ListenAndServe(":3000", r)
}

func setupServer() chi.Router {
	bookRepo := NewInMemoryBookRepository()
	bookHandler := NewBookHandler(bookRepo)

	r := chi.NewRouter()
	r.Use(LoggerMiddleware)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})
	r.Mount("/api", BookRoutes(bookHandler))
	return r
}

func BookRoutes(bh *BookHandler) chi.Router {
	r := chi.NewRouter()
	
	r.Get("/books", bh.GetBooks)
	r.Post("/books", bh.CreateBook)
	r.Get("/books/{id}", bh.GetBook)
	r.Put("/books/{id}", bh.UpdateBook)
	r.Delete("/books/{id}", bh.DeleteBook)
	
	return r
}