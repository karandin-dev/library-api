package readers

import (
	"errors"
	"time"
)

type Service struct {
	storage Storage
}

func NewService(s Storage) *Service {
	return &Service{storage: s}
}

// ---------- CREATE ----------
func (s *Service) Create(firstName, lastName, email, birthdate string) (Reader, error) {
	if firstName == "" || lastName == "" || email == "" || birthdate == "" {
		return Reader{}, errors.New("all fields are required")
	}

	// Парсим дату
	bd, err := time.Parse("2006-01-02", birthdate)
	if err != nil {
		return Reader{}, errors.New("invalid birthdate format: expected YYYY-MM-DD")
	}

	r := Reader{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		BirthDate: bd,
	}

	return s.storage.Create(r)
}

// ---------- READ ----------
func (s *Service) GetAll() ([]Reader, error) {
	return s.storage.GetAll()
}

func (s *Service) GetByID(id int) (Reader, error) {
	return s.storage.GetByID(id)
}

// ---------- UPDATE ----------
func (s *Service) Update(id int, input UpdateReaderInput) (Reader, error) {
	// Получаем данные из БД
	r, err := s.storage.GetByID(id)
	if err != nil {
		return Reader{}, err
	}

	// Меняем только то, что пришло
	if input.FirstName != nil {
		r.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		r.LastName = *input.LastName
	}
	if input.Email != nil {
		r.Email = *input.Email
	}
	if input.BirthDate != nil {
		bd, err := time.Parse("2006-01-02", *input.BirthDate)
		if err != nil {
			return Reader{}, errors.New("invalid birthdate format: expected YYYY-MM-DD")
		}
		r.BirthDate = bd
	}

	return s.storage.Update(r)
}

// ---------- DELETE ----------
func (s *Service) Delete(id int) error {
	return s.storage.Delete(id)
}
