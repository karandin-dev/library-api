package loans

import "github.com/jmoiron/sqlx"

type SQLStorage struct {
	db *sqlx.DB
}

func NewSQLStorage(db *sqlx.DB) *SQLStorage {
	return &SQLStorage{db: db}
}

// Создать выдачу книги
func (s *SQLStorage) Create(l Loan) (Loan, error) {
	query := `
        INSERT INTO loans (reader_id, book_id)
        VALUES ($1, $2)
        RETURNING id, taken_at;
    `

	err := s.db.QueryRow(query, l.ReaderID, l.BookID).Scan(&l.ID, &l.TakenAt)
	return l, err
}

// Получить информацию по выдаче
func (s *SQLStorage) GetByID(id int) (Loan, error) {
	var loan Loan

	query := `
        SELECT id, reader_id, book_id, taken_at, returned_at
        FROM loans
        WHERE id = $1;
    `

	err := s.db.Get(&loan, query, id)
	return loan, err
}

// Получить историю выдач читателя
func (s *SQLStorage) GetReaderLoans(readerID int) ([]Loan, error) {
	var list []Loan

	query := `
        SELECT id, reader_id, book_id, taken_at, returned_at
        FROM loans
        WHERE reader_id = $1
        ORDER BY taken_at DESC;
    `

	err := s.db.Select(&list, query, readerID)
	return list, err
}

// Получить историю выдач конкретной книги
func (s *SQLStorage) GetBookLoans(bookID int) ([]Loan, error) {
	var list []Loan

	query := `
        SELECT id, reader_id, book_id, taken_at, returned_at
        FROM loans
        WHERE book_id = $1
        ORDER BY taken_at DESC;
    `

	err := s.db.Select(&list, query, bookID)
	return list, err
}

// Вернуть книгу (закрыть выдачу)
func (s *SQLStorage) ReturnLoan(id int) error {
	query := `
        UPDATE loans
        SET returned_at = NOW()
        WHERE id = $1;
    `

	_, err := s.db.Exec(query, id)
	return err
}
