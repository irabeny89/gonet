package middleware

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/irabeny89/gonet/types"
)

// RateLimitModel represents a rate limit entry in the database.
type RateLimitModel struct {
	db types.DB
	ID int64 `json:"id"`
	// number of visits
	Count int64  `json:"count"`
	IP    string `json:"ip"`
	// request url
	URI string `json:"uri"`
	// max time allowed
	EndAt     time.Time `json:"end_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	RatelimitCtxKey = "ratelimitPayload"
	tableName       = "ratelimits"
	timeFmt         = "strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"
)

func logErr(msg, errMsg string, exit bool) {
	name := "mdw/ratelimit"
	template := "%s: %s\n- %s"
	if exit {
		log.Fatalf(template, name, msg, errMsg)
	} else {
		log.Printf(template, name, msg, errMsg)
	}
}

// InitRatelimit creates the ratelimit table
// and its updated_at trigger if they do not yet exist,
// committing all schema changes in a single database t transaction.
func InitRatelimit(db types.DB) error {
	tableQuery := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			count INTEGER NOT NULL DEFAULT 1,
			ip TEXT NOT NULL,
			uri TEXT NOT NULL,
			end_at TEXT NOT NULL,
			created_at TEXT DEFAULT (%[2]s),
			updated_at TEXT DEFAULT (%[2]s)
		);
	`, tableName, timeFmt)
	triggerQuery := fmt.Sprintf(`
		CREATE TRIGGER updated_at_update
		AFTER UPDATE ON %[1]s
		FOR EACH ROW
		BEGIN
			UPDATE %[1]s
			SET updated_at = %[2]s
			WHERE id = old.id;
		END;
	`, tableName, timeFmt)

	var (
		trx *sql.Tx
		err error
	)
	trx, err = db.Begin()
	_, err = trx.Exec(tableQuery)
	_, err = trx.Exec(triggerQuery)
	err = trx.Commit()

	return err
}
func newRatelimit(db types.DB) RateLimitModel {
	return RateLimitModel{db: db}
}
func (r *RateLimitModel) save(ip, uri string, endAt time.Time) error {
	end := endAt.UTC().Format(time.RFC3339)
	query := fmt.Sprintf(`
		INSERT INTO %s (ip, uri, end_at)
		VALUES (?, ?, ?);
	`, tableName)

	if _, err := r.db.Exec(query, ip, uri, end); err != nil {
		return err
	}
	return nil
}
func (r RateLimitModel) findByIP(ip string) (*RateLimitModel, error) {
	query := fmt.Sprintf(`
		SELECT id, ip, uri, count, end_at, created_at, updated_at
		FROM %s
		WHERE ip = ?
	`, tableName)

	// Link the db connection so it isn't nil
	rl := RateLimitModel{db: r.db}
	var (
		endAt, createdAt, updatedAt string
	)
	err := rl.db.QueryRow(query, ip).Scan(&rl.ID, &rl.IP, &rl.URI, &rl.Count, &endAt, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	if rl.EndAt, err = time.Parse(time.RFC3339, endAt); err != nil {
		return nil, err
	}
	if rl.CreatedAt, err = time.Parse(time.RFC3339, createdAt); err != nil {
		return nil, err
	}
	if rl.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt); err != nil {
		return nil, err
	}

	return &rl, err
}

func (r *RateLimitModel) switchByIP(ip string) error {
	query := fmt.Sprintf(`
		SELECT id, ip, uri, count, end_at, created_at, updated_at
		FROM %s
		WHERE ip = ?
	`, tableName)
	return r.db.QueryRow(query, ip).Scan(&r.ID, &r.IP, &r.URI, &r.Count, &r.EndAt, &r.CreatedAt, &r.UpdatedAt)
}
func (r *RateLimitModel) restart(newEndAt time.Time) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET count = 1, end_at = ?
		WHERE id = ?;
	`, tableName)

	// Persist to database AND update the receiver object in one step
	if _, err := r.db.Exec(query, newEndAt, r.ID); err != nil {
		return err
	}
	return nil
}
func (r *RateLimitModel) incrementCount() error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET count = count + 1
		WHERE id = ?
	`, tableName)

	// Persist to database AND update the receiver object in one step
	if _, err := r.db.Exec(query, r.ID); err != nil {
		return err
	}
	return nil
}

// Ratelimit. This function implements rate limiting based on IP address,
// querying the database to either create a new limit record or retrieve
// and update an existing one. It handles window expiration, database
// failures, and logs errors internally before proceeding with request
// handling.
//
// Ensure to call InitRatelimit (most in main) first.
func Ratelimit(db types.DB, max int, wait time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			URI   = r.RequestURI
			now   = time.Now()
			endAt = now.Add(wait)
		)

		ip, _, hasIP := strings.Cut(r.RemoteAddr, ":")
		if !hasIP {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		ratelimit := newRatelimit(db)
		existing, err := ratelimit.findByIP(ip)

		// SCENARIO 1: Brand new IP (Insert record)
		if err != nil && errors.Is(err, sql.ErrNoRows) {
			if err := ratelimit.save(ip, URI, endAt); err != nil {
				logErr("failed to create rate limit", err.Error(), false)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			rl, err := ratelimit.findByIP(ip)
			if err != nil {
				logErr("failed to find rate limit", err.Error(), false)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			ctx := context.WithValue(r.Context(), RatelimitCtxKey, *rl)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// SCENARIO 2: Database Query Failure
		if err != nil {
			logErr("failed to find rate limit", err.Error(), false)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// SCENARIO 3: Rate limit window expired (Reset window and count)
		if now.After(existing.EndAt) {
			if err := existing.restart(endAt); err != nil {
				logErr("failed to restart count", err.Error(), false)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			ctx := context.WithValue(r.Context(), RatelimitCtxKey, *existing)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// SCENARIO 4: Rate limit hit max allowance (Block request)
		if existing.Count >= int64(max) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		// SCENARIO 5: Within limit window (Increment count)
		if err := existing.incrementCount(); err != nil {
			logErr("failed to increment count", err.Error(), false)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), RatelimitCtxKey, *existing)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
