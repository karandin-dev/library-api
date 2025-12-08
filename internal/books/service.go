package books

type Service struct {
	storage Storage
}

func NewService(s Storage) *Service {
	return &Service{storage: s}
}

func (s *Service) Create(title, author string, year int, genre string, copies int) (Book, error) {
	book := Book{
		Title:  title,
		Author: author,
		Year:   year,
		Genre:  genre,
		Copies: copies,
	}

	return s.storage.Create(book)
}

func (s *Service) GetAll() ([]Book, error) {
	return s.storage.GetAll()
}

func (s *Service) GetByID(id int) (Book, error) {
	return s.storage.GetByID(id)
}

func (s *Service) Update(id int, input UpdateBookInput) (Book, error) {
	book, err := s.storage.GetByID(id)
	if err != nil {
		return Book{}, err
	}

	if input.Title != nil {
		book.Title = *input.Title
	}
	if input.Author != nil {
		book.Author = *input.Author
	}
	if input.Year != nil {
		book.Year = *input.Year
	}
	if input.Genre != nil {
		book.Genre = *input.Genre
	}
	if input.Copies != nil {
		book.Copies = *input.Copies
	}

	return s.storage.Update(book)
}

func (s *Service) Delete(id int) error {
	return s.storage.Delete(id)
}
