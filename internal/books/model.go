package books

import "time"

type Book struct {
	ID        int       `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Author    string    `json:"author" db:"author"`
	Year      int       `json:"year" db:"year"`
	Genre     string    `json:"genre" db:"genre"`
	Copies    int       `json:"copies" db:"copies"` // количество доступных экземпляров
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type UpdateBookInput struct {
	Title  *string `json:"title"`
	Author *string `json:"author"`
	Year   *int    `json:"year"`
	Genre  *string `json:"genre"`
	Copies *int    `json:"copies"`
}
