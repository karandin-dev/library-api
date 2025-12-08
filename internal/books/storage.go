package books

import "github.com/jmoiron/sqlx"

type Storage interface {
	Create(Book) (Book, error)
	GetAll() ([]Book, error)
	GetByID(int) (Book, error)
	Update(Book) (Book, error)
	Delete(int) error
}

type SQLStorage struct {
	db *sqlx.DB
}

func NewSQLStorage(db *sqlx.DB) *SQLStorage {
	return &SQLStorage{db: db}
}

func (s *SQLStorage) Create(b Book) (Book, error) {
	query := `
		INSERT INTO books (title, author, year, genre, copies)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at;
	`

	err := s.db.QueryRow(
		query,
		b.Title,
		b.Author,
		b.Year,
		b.Genre,
		b.Copies,
	).Scan(&b.ID, &b.CreatedAt)

	return b, err
}

func (s *SQLStorage) GetAll() ([]Book, error) {
	var list []Book

	query := `
		SELECT id, title, author, year, genre, copies, created_at
		FROM books;
	`

	err := s.db.Select(&list, query)
	return list, err
}

func (s *SQLStorage) GetByID(id int) (Book, error) {
	var b Book

	query := `
		SELECT id, title, author, year, genre, copies, created_at
		FROM books
		WHERE id = $1;
	`

	err := s.db.Get(&b, query, id)
	return b, err
}

func (s *SQLStorage) Update(b Book) (Book, error) {
	query := `
		UPDATE books
		SET title = $1,
			author = $2,
			year = $3,
			genre = $4,
			copies = $5
		WHERE id = $6;
	`

	_, err := s.db.Exec(
		query,
		b.Title,
		b.Author,
		b.Year,
		b.Genre,
		b.Copies,
		b.ID,
	)

	return b, err
}

func (s *SQLStorage) Delete(id int) error {
	query := `DELETE FROM books WHERE id = $1;`
	_, err := s.db.Exec(query, id)
	return err
}
