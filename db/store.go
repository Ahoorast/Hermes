package db

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    "os"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

type Store struct {
    DB *sql.DB
}

var ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")

func Connect(ctx context.Context) (*Store, error) {
    connString := os.Getenv("DATABASE_URL")
    if connString == "" {
        user := os.Getenv("DB_USER")
        pass := os.Getenv("DB_PASSWORD")
        host := os.Getenv("DB_HOST")
        port := os.Getenv("DB_PORT")
        name := os.Getenv("DB_NAME")
        if host == "" {
            host = "localhost"
        }
        if port == "" {
            port = "5432"
        }
        if user == "" || name == "" {
            return nil, ErrMissingDatabaseURL
        }
        connString = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
    }

    db, err := sql.Open("pgx", connString)
    if err != nil {
        return nil, err
    }
    // Fast fail if unreachable
    db.SetConnMaxLifetime(time.Hour)
    db.SetMaxOpenConns(5)
    db.SetMaxIdleConns(5)
    if err := db.PingContext(ctx); err != nil {
        return nil, err
    }

    return &Store{DB: db}, nil
}

// User represents a Telegram user stored in the database.
type User struct {
    ID           int64
    TelegramID   int64
    Username     sql.NullString
    FirstName    sql.NullString
    LastName     sql.NullString
    IsBot        bool
    LanguageCode sql.NullString
}

// UpsertUser inserts or updates a user record based on the unique telegram_id.
// It returns the database id of the user in the provided struct.
func (s *Store) UpsertUser(ctx context.Context, user *User) error {
    if s == nil || s.DB == nil {
        return errors.New("nil store or database")
    }

    const query = `
        INSERT INTO users (telegram_id, username, first_name, last_name, is_bot, language_code)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (telegram_id) DO UPDATE SET
            username = EXCLUDED.username,
            first_name = EXCLUDED.first_name,
            last_name = EXCLUDED.last_name,
            is_bot = EXCLUDED.is_bot,
            language_code = EXCLUDED.language_code
        RETURNING id;
    `

    return s.DB.QueryRowContext(
        ctx,
        query,
        user.TelegramID,
        user.Username,
        user.FirstName,
        user.LastName,
        user.IsBot,
        user.LanguageCode,
    ).Scan(&user.ID)
}
