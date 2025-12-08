package loans

import "time"

type Loan struct {
	ID         int        `json:"id" db:"id"`
	ReaderID   int        `json:"reader_id" db:"reader_id"`
	BookID     int        `json:"book_id" db:"book_id"`
	TakenAt    time.Time  `json:"taken_at" db:"taken_at"`
	ReturnedAt *time.Time `json:"returned_at" db:"returned_at"`
}

type CreateLoanInput struct {
	ReaderID int `json:"reader_id"`
	BookID   int `json:"book_id"`
}
type Storage interface {
	Create(Loan) (Loan, error)
	GetByID(int) (Loan, error)
	GetReaderLoans(readerID int) ([]Loan, error)
	GetBookLoans(bookID int) ([]Loan, error)
	ReturnLoan(id int) error
}
