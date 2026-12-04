package session

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/irabeny89/gonet/helper"
	"github.com/irabeny89/gonet/internal/config"
)

type DBQuerier interface {
	// Exec executes a query without returning any rows.
	// The args are for any placeholder parameters in the query.
	//
	// Exec uses [context.Background] internally; to specify the context, use
	// [DB.ExecContext].
	Exec(query string, args ...any) (sql.Result, error)
	// ExecContext executes a query without returning any rows.
	// The args are for any placeholder parameters in the query.
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	// QueryRow executes a prepared query statement with the given arguments.
	// If an error occurs during the execution of the statement, that error will
	// be returned by a call to Scan on the returned [*Row], which is always non-nil.
	// If the query selects no rows, the [*Row.Scan] will return [ErrNoRows].
	// Otherwise, the [*Row.Scan] scans the first selected row and discards
	// the rest.
	//
	// Example usage:
	//
	//	var name string
	//	err := nameByUseridStmt.QueryRow(id).Scan(&name)
	//
	// QueryRow uses [context.Background] internally; to specify the context, use
	// [Stmt.QueryRowContext].
	QueryRow(query string, args ...any) *sql.Row
}

type Model struct {
	ID        int64
	UserID    int64
	Token     string
	ExpiredAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Repo struct{ DB DBQuerier }

func NewRepo(db DBQuerier) *Repo {
	return &Repo{db}
}

// ensureTable creates the session table with primary key, user foreign key, and timestamp fields if
// it doesn't exist. It handles errors from the database execution and returns nil on success.
func (r *Repo) ensureTable(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			token TEXT NOT NULL UNIQUE,
			expired_at TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (%[3]s),
            updated_at TEXT NOT NULL DEFAULT (%[3]s),
            FOREIGN KEY(user_id)
            REFERENCES %[2]s(id)
            ON DELETE CASCADE
		)
	`, config.SessionTable, config.UserTable, config.TimeNowFmt)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("failed to create user table: %w", err)
	}
	return nil
}

// ensureUpdateTrigger creates a database trigger to automatically update the record's timestamp on
// modification. It executes the SQL creation command with fallback logic to handle existing
// triggers safely.
func (r *Repo) ensureUpdateTrigger(ctx context.Context) error {
	q := fmt.Sprintf(`
	CREATE TRIGGER IF NOT EXISTS trg_%[1]s_updated
	AFTER UPDATE ON %[1]s
	BEGIN
      UPDATE %[1]s
      SET updated_at = %[2]s
      WHERE id = NEW.id;
	END;
	`, config.SessionTable, config.TimeNowFmt)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("failed to create session updated_at trigger: %w", err)
	}
	return nil
}

// ensureIndex creates or verifies a database index on the session table's user_id column to
// optimize query performance. This function uses an `CREATE INDEX IF NOT EXISTS` statement to
// safely avoid duplicate key errors during initialization.
func (r *Repo) ensureIndex(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%[1]s_user_id
		ON %[1]s(user_id);
	`, config.SessionTable)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("failed to create session user_id index %w", err)
	}
	return nil
}

// Inserts a session record into the database with the provided user ID and expiration time. This
// operation returns an error if the SQL execution fails.
func (r *Repo) Insert(uID int64, token, exp string) error {
	q := fmt.Sprintf(`
		INSERT INTO %s (user_id, token, expired_at)
		VALUES (?, ?, ?)
	`, config.SessionTable)
	if _, err := r.DB.Exec(q, uID, token, exp); err != nil {
		return fmt.Errorf("failed to insert session: %w", err)
	}
	return nil
}

// byID retrieves a single Model record from the database by its unique identifier. It queries the
// session table, scans the raw data, and converts timestamp strings into proper time objects before
// returning the result.
func (r *Repo) byID(id int64) (*Model, error) {
	q := fmt.Sprintf(`
		SELECT id, user_id, token, expired_at, created_at, updated_at
		FROM %s
		WHERE id = ?
	`, config.SessionTable)

	s := &Model{}
	var (
		exp, createdAt, updatedAt string
	)
	row := r.DB.QueryRow(q, id)
	if err := row.Scan(&s.ID, &s.UserID, &s.Token, &exp, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan session from select: %w", err)
	}
	var err error
	s.ExpiredAt, s.CreatedAt, s.UpdatedAt, err = helper.ParseTime(exp, createdAt, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse session time: %w", err)
	}

	return s, nil
}

// ByUserID retrieves the user session model by its unique identifier using a single-row query. This
// function parses timestamp fields and returns the populated model along with any encountered
// errors.
func (r *Repo) ByUserID(uID int64) (*Model, error) {
	q := fmt.Sprintf(`
		SELECT id, user_id, token, expired_at, created_at, updated_at
		FROM %s
		WHERE user_id = ?
	`, config.SessionTable)

	var (
		exp, createdAt, updatedAt string
	)
	s := &Model{}
	row := r.DB.QueryRow(q, uID)
	if err := row.Scan(&s.ID, &s.UserID, &s.Token, &exp, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan session from select: %w", err)
	}

	var err error
	s.ExpiredAt, s.CreatedAt, s.UpdatedAt, err = helper.ParseTime(exp, createdAt, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse session time: %w", err)
	}

	return s, nil
}

// ByToken retrieves a session by matching its token value against the session table. It scans the
// selected columns into a new Model, parses the timestamp fields with helper.ParseTime, and returns
// the model or an error.
func (r *Repo) ByToken(t string) (*Model, error) {
	q := fmt.Sprintf(`
	SELECT id, user_id, token, expired_at, created_at, updated_at
	FROM %s
	WHERE token = ?
	`, config.SessionTable)

	var (
		exp, createdAt, updatedAt string
	)
	s := &Model{}
	row := r.DB.QueryRow(q, t)
	if err := row.Scan(&s.ID, &s.UserID, &s.Token, &exp, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan session from select: %w", err)
	}

	var err error
	s.ExpiredAt, s.CreatedAt, s.UpdatedAt, err = helper.ParseTime(exp, createdAt, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse session time: %w", err)
	}

	return s, nil
}

// Expire marks a session as expired by setting its expiration time to the previous second. It
// executes an UPDATE on the session table and returns an error if the query fails.
func (r *Repo) Expire(sID int64) error {
	now := time.Now().UTC()
	t := now.Add(-time.Second).Format(time.RFC3339)
	q := fmt.Sprintf("UPDATE %s SET expired_at = '%s' WHERE id = ?", config.SessionTable, t)

	if _, err := r.DB.Exec(q, sID); err != nil {
		return fmt.Errorf("failed to update session expire: %w", err)
	}
	return nil
}
