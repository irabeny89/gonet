package auth

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type sessionDBQuerier interface {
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

type session struct {
	ID        int64
	user_id   int64
	ExpiredAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
type sessionRepo struct{ DB sessionDBQuerier }
type sessionService struct{ DB sessionDBQuerier }

func parseTime(exp, cAt, uAt string) (expiredAt, createdAt, updatedAt time.Time, err error) {
	// expired at time parsing
	expiredAt, err = time.Parse(time.RFC3339, exp)
	if err != nil {
		return expiredAt, createdAt, updatedAt, err
	}
	// created at time parsing
	createdAt, err = time.Parse(time.RFC3339, cAt)
	if err != nil {
		return expiredAt, createdAt, updatedAt, err
	}
	// updated at time parsing
	updatedAt, err = time.Parse(time.RFC3339, uAt)
	if err != nil {
		return expiredAt, createdAt, updatedAt, err
	}
	return expiredAt, createdAt, updatedAt, err
}

// NOTE: Repository

func newSessionRepo(db sessionDBQuerier) *sessionRepo {
	return &sessionRepo{db}
}
func (r *sessionRepo) ensureTable(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			expired_at TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (%[3]s),
            updated_at TEXT NOT NULL DEFAULT (%[3]s),
            FOREIGN KEY(user_id) REFERENCES %[2]s(id) ON DELETE CASCADE
		)
	`, sessionTable, userTable, timeFmt)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
func (r *sessionRepo) ensureUpdateTrigger(ctx context.Context) error {
	q := fmt.Sprintf(`
	CREATE TRIGGER IF NOT EXISTS trg_%[1]s_updated
	AFTER UPDATE ON %[1]s
	BEGIN
      UPDATE %[1]s
      SET updated_at = %[2]s
      WHERE id = NEW.id;
	END;
	`, sessionTable, timeFmt)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
func (r *sessionRepo) ensureIndex(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%[1]s_user_id
		ON %[1]s(user_id);
	`, sessionTable)
	if _, err := r.DB.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
func (r *sessionRepo) insert(uID int64, exp string) error {
	q := fmt.Sprintf(`
		INSERT INTO %s (user_id, expired_at)
		VALUES (?, ?)
	`, sessionTable)
	if _, err := r.DB.Exec(q, uID, exp); err != nil {
		return err
	}
	return nil
}
func (r *sessionRepo) byID(id int64) (*session, error) {
	q := fmt.Sprintf(`
		SELECT id, user_id, expired_at, created_at, updated_at
		FROM %s
		WHERE id = ?
	`, sessionTable)
	s := &session{}

	var (
		exp, createdAt, updatedAt string
	)
	row := r.DB.QueryRow(q, id)
	if err := row.Scan(&s.ID, &s.user_id, &exp, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	var err error
	s.ExpiredAt, s.CreatedAt, s.UpdatedAt, err = parseTime(exp, createdAt, updatedAt)
	if err != nil {
		return nil, err
	}

	return s, nil
}
func (r *sessionRepo) byUserID(uID int64) (*session, error) {
	q := fmt.Sprintf(`
		SELECT id, user_id, expired_at, created_at, updated_at
		FROM %s
		WHERE user_id = ?
	`, sessionTable)

	var (
		exp, createdAt, updatedAt string
	)
	s := &session{}
	row := r.DB.QueryRow(q, uID)
	if err := row.Scan(&s.ID, &s.user_id, &exp, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	var err error
	s.ExpiredAt, s.CreatedAt, s.UpdatedAt, err = parseTime(exp, createdAt, updatedAt)
	if err != nil {
		return nil, err
	}

	return s, nil
}

// NOTE: Service

func newSessionService(db sessionDBQuerier) *sessionService {
	return &sessionService{db}
}
func (s *sessionService) initStore(ctx context.Context) error {
	r := newSessionRepo(s.DB)
	if err := r.ensureTable(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure table: %w", err)
	}
	if err := r.ensureUpdateTrigger(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure update trigger: %w", err)
	}
	if err := r.ensureIndex(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure index: %w", err)
	}
	return nil
}
