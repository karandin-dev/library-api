package loans

import (
	"errors"
	"time"
)

var (
	ErrNoCopies      = errors.New("нет доступных экземпляров")
	ErrLimitExceeded = errors.New("читатель превысил лимит книг")
	ErrAlreadyTaken  = errors.New("книга уже выдана этому читателю")
)

type Service struct {
	storage Storage
	readers ReadersProvider
	books   BooksProvider
}

func NewService(s Storage, r ReadersProvider, b BooksProvider) *Service {
	return &Service{
		storage: s,
		readers: r,
		books:   b,
	}
}

// Выдать книгу
func (s *Service) TakeBook(readerID, bookID int) (Loan, error) {

	// 1. Проверяем, что читатель существует
	_, err := s.readers.GetByID(readerID)
	if err != nil {
		return Loan{}, err
	}

	// 2. Проверяем, что книга существует
	book, err := s.books.GetByID(bookID)
	if err != nil {
		return Loan{}, err
	}

	// 3. Проверяем доступные копии
	activeLoans, _ := s.storage.GetBookLoans(bookID)
	activeCount := 0
	for _, l := range activeLoans {
		if l.ReturnedAt == nil { // книга ещё на руках
			activeCount++
		}
	}
	if activeCount >= book.Copies {
		return Loan{}, ErrNoCopies
	}

	// 4. Проверяем лимит читателя (например, не более 5 книг)
	readerLoans, _ := s.storage.GetReaderLoans(readerID)
	unreturned := 0
	for _, l := range readerLoans {
		if l.ReturnedAt == nil {
			unreturned++
		}
	}
	if unreturned >= 5 {
		return Loan{}, ErrLimitExceeded
	}

	// 5. Проверяем, не выдана ли книга уже этому читателю
	for _, l := range readerLoans {
		if l.BookID == bookID && l.ReturnedAt == nil {
			return Loan{}, ErrAlreadyTaken
		}
	}

	// 6. Всё ок → создаём выдачу
	newLoan := Loan{
		ReaderID: readerID,
		BookID:   bookID,
		TakenAt:  time.Now(),
	}

	return s.storage.Create(newLoan)
}

// Вернуть книгу
func (s *Service) ReturnBook(loanID int) error {
	return s.storage.ReturnLoan(loanID)
}

// История для читателя
func (s *Service) GetReaderHistory(readerID int) ([]Loan, error) {
	return s.storage.GetReaderLoans(readerID)
}

// История для книги
func (s *Service) GetBookHistory(bookID int) ([]Loan, error) {
	return s.storage.GetBookLoans(bookID)
}
