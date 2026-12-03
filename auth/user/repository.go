package user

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
	Email     string
	Code      string
	Role      string
	ExpiredAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
type Repo struct{ db DBQuerier }

func NewRepo(db DBQuerier) *Repo {
	return &Repo{db}
}
func (ur *Repo) ensureTable(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
     	  email TEXT NOT NULL UNIQUE,
          code TEXT NOT NULL,
          role TEXT NOT NULL DEFAULT 'user',
          expired_at TEXT NOT NULL,
          created_at TEXT NOT NULL DEFAULT (%[2]s),
          updated_at TEXT NOT NULL DEFAULT (%[2]s)
        )
        `, config.UserTable, config.TimeNowFmt)
	if _, err := ur.db.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("failed to create user table: %w", err)
	}
	return nil
}
func (ur *Repo) ensureUpdateTrigger(ctx context.Context) error {
	q := fmt.Sprintf(`
	CREATE TRIGGER IF NOT EXISTS trg_%[1]s_updated
	AFTER UPDATE ON %[1]s
	BEGIN
      UPDATE %[1]s
      SET updated_at = %[2]s
      WHERE id = NEW.id;
	END;
	`, config.UserTable, config.TimeNowFmt)
	if _, err := ur.db.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("failed to create user updated_at trigger: %w", err)
	}
	return nil
}
func (ur *Repo) insert(email, code, role, exp string) error {
	q := fmt.Sprintf(`
		INSERT INTO %s (
		  email, code, role, expired_at
		) VALUES (?, ?, ?, ?)
	`, config.UserTable)
	if _, err := ur.db.Exec(q, email, code, role, exp); err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}
	return nil
}
func (ur *Repo) byEmail(email string) (*Model, error) {
	q := fmt.Sprintf(`
	SELECT id, email, code, role, expired_at, created_at, updated_at
	FROM %s
	WHERE email = ?
	`, config.UserTable)
	u := &Model{}
	var (
		expiredAt = ""
		createdAt = ""
		updatedAt = ""
	)
	row := ur.db.QueryRow(q, email)
	if err := row.Scan(&u.ID, &u.Email, &u.Code, &u.Role, &expiredAt, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan user fields: %w", err)
	}
	var tErr error
	u.ExpiredAt, u.CreatedAt, u.UpdatedAt, tErr = helper.ParseTime(expiredAt, createdAt, updatedAt)
	if tErr != nil {
		return nil, fmt.Errorf("failed to parse user time columns: %w", tErr)
	}
	return u, nil
}
func (ur *Repo) updateAccess(id int64, c, e string) error {
	q := fmt.Sprintf(`
		UPDATE
			%s
		SET
			code = ?,
			expired_at = ?
		WHERE
			id = ?
	`, config.UserTable)
	if _, err := ur.db.Exec(q, c, e, id); err != nil {
		return fmt.Errorf("failed to update user using code and expiry: %w", err)
	}
	return nil
}
