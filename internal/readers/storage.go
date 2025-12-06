package readers

import "github.com/jmoiron/sqlx"

type Storage interface {
	Create(Reader) (Reader, error)
	GetAll() ([]Reader, error)
	GetByID(int) (Reader, error)
	Update(Reader) (Reader, error)
	Delete(int) error
}

type SQLStorage struct {
	db *sqlx.DB
}

func NewSQLStorage(db *sqlx.DB) *SQLStorage {
	return &SQLStorage{db: db}
}

func (s *SQLStorage) Create(r Reader) (Reader, error) {
	query := `
		INSERT INTO readers (first_name, last_name, birthdate, email)
		VALUES ($1, $2, $3, $4)
		RETURNING id;
	`

	err := s.db.QueryRow(
		query,
		r.FirstName,
		r.LastName,
		r.BirthDate,
		r.Email,
	).Scan(&r.ID)

	return r, err
}

func (s *SQLStorage) GetAll() ([]Reader, error) {
	var list []Reader

	query := `
		SELECT id, first_name, last_name, birthdate, email
		FROM readers;
	`

	err := s.db.Select(&list, query)
	return list, err
}

func (s *SQLStorage) GetByID(id int) (Reader, error) {
	var r Reader

	query := `
		SELECT id, first_name, last_name, birthdate, email
		FROM readers
		WHERE id = $1;
	`

	err := s.db.Get(&r, query, id)
	return r, err
}

func (s *SQLStorage) Update(r Reader) (Reader, error) {
	query := `
		UPDATE readers
		SET first_name = $1,
			last_name = $2,
			birthdate = $3,
			email = $4
		WHERE id = $5;
	`

	_, err := s.db.Exec(
		query,
		r.FirstName,
		r.LastName,
		r.BirthDate,
		r.Email,
		r.ID,
	)

	return r, err
}

func (s *SQLStorage) Delete(id int) error {
	query := `DELETE FROM readers WHERE id = $1;`
	_, err := s.db.Exec(query, id)
	return err
}
