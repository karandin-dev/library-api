# Library API

Учебный backend-сервис на Go для управления библиотекой.  
API позволяет работать с читателями и книгами: создавать, получать, обновлять и удалять записи.

Стек:
- **Go (Golang)**
- **Gin** — HTTP-фреймворк
- **PostgreSQL**
- **sqlx**
- **Clean architecture (handler → service → storage)**

---

***Запуск проекта***

Настрой .env

В корне проекта создайте файл:

```
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=librarydb
SSL_MODE=disable
```

**Создание таблицы**

```
sql
CREATE TABLE readers (
    id SERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    birthdate DATE NOT NULL,
    email TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    year INT NOT NULL,
    genre TEXT NOT NULL,
    copies INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

# Books
➤ Создать книгу

```
POST /books/
{
  "title": "The Lord of the Rings",
  "author": "J. R. R. Tolkien",
  "year": 1954,
  "genre": "Fantasy",
  "copies": 3
}
```
➤ Получить все книги


```
GET /books/
```
➤ Получить книгу

```
GET /books/{id}
```

➤ Обновить книгу
```
PATCH /books/{id}

{
  "genre": "Epic Fantasy",
  "copies": 5
}
```
➤ Удалить книгу

```
DELETE /books/{id}
```

# Readers
➤ Создать читателя

```
POST /readers/

{
  "first_name": "Alex",
  "last_name": "Karandin",
  "email": "alex@example.com",
  "birthdate": "1995-04-12"
}
```

➤ Получить всех читателей

```
GET /readers/
```
➤ Получить читателя

```
GET /readers/{id}
```
➤ Обновить

```
PATCH /readers/{id}

{
  "email": "new@example.com"
}
```
➤ Удалить
```
DELETE /readers/{id}
```
# Loans

➤ Выдать книгу

```
POST /loans
{
  "reader_id": 1,
  "book_id": 3
}
```
➤ Вернуть книгу
```
PATCH /loans/:id/return
```

➤ История выдач конкретного читателя
```
GET /loans/reader/:id
```

➤ История выдачи конкретной книги
```
GET /loans/book/:id
```

# Архитектура проекта
```internal/
    readers/
        model.go
        storage.go
        service.go
        handler.go
    books/
        model.go
        storage.go
        service.go
        handler.go
    loans/
        model.go
        storage.go
        service.go
        handler.go
    config/
cmd/
    main.go
```

Handler — HTTP слой
Service — бизнес-логика
Storage — PostgreSQL (sqlx)

# Планы развития проекта

✔ Добавил систему выдачи книг (loans) - 8.12.2025

- Добавить Docker и docker-compose

- Добавить middleware (логирование)

- Написать юнит-тесты

- Добавить аутентификацию JWT


