package loans

import (
	"library-api/internal/books"
	"library-api/internal/readers"
)

type ReadersProvider interface {
	GetByID(id int) (readers.Reader, error)
}

type BooksProvider interface {
	GetByID(id int) (books.Book, error)
}
