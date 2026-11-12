package types

import "database/sql"

type DB interface {
	// Begin starts a transaction. The default isolation level is dependent on
	// the driver.
	//
	// Begin uses [context.Background] internally; to specify the context, use
	// [DB.BeginTx].
	Begin() (*sql.Tx, error)
	// Query executes a prepared query statement with the given arguments
	// and returns the query results as a *Rows.
	//
	// Query uses [context.Background] internally; to specify the context, use
	// [Stmt.QueryContext].
	Query(query string, args ...any) (*sql.Rows, error)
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
	// Exec executes a query without returning any rows.
	// The args are for any placeholder parameters in the query.
	//
	// Exec uses [context.Background] internally; to specify the context, use
	// [DB.ExecContext].
	Exec(query string, args ...any) (sql.Result, error)
}

type Logger interface {
	Error(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
}
