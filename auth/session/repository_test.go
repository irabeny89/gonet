package session

import (
	"testing"
	"time"

	"github.com/irabeny89/gosqlitex/v2"
)

var db, err = gosqlitex.MemoryDB()

// setupUser creates the gonet_auth table and inserts a sample user record.
// It defines the database schema for storing user credentials using sqlite3.
func setupUser() {
	db.Exec("CREATE TABLE gonet_auth (id INTEGER PRIMARY KEY AUTOINCREMENT, email TEXT)")
	db.Exec("INSERT INTO gonet_auth (email) VALUES ('a@b.c')")
}

func TestRepo_ensureTable(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db      DBQuerier
		wantErr bool
	}{
		{
			"Successful table creation",
			db,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRepo(tt.db)
			gotErr := r.ensureTable(t.Context())
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ensureTable() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ensureTable() succeeded unexpectedly")
			}
		})
	}
}

func TestRepo_ensureUpdateTrigger(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db      DBQuerier
		wantErr bool
	}{
		{
			"Successful update trigger added",
			db,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			r := NewRepo(tt.db)
			if err := r.ensureTable(ctx); err != nil {
				t.Fatalf("failed to create table: %v", err)
			}
			gotErr := r.ensureUpdateTrigger(ctx)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ensureUpdateTrigger() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ensureUpdateTrigger() succeeded unexpectedly")
			}
		})
	}
}

func TestRepo_ensureIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db      DBQuerier
		wantErr bool
	}{
		{
			"Successful index creation",
			db,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			r := NewRepo(tt.db)
			if err := r.ensureTable(ctx); err != nil {
				t.Fatalf("failed to create table: %v", err)
			}
			gotErr := r.ensureIndex(t.Context())
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ensureIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ensureIndex() succeeded unexpectedly")
			}
		})
	}
}

func TestRepo_Insert(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		uID     int64
		token   string
		exp     string
		wantErr bool
	}{
		{
			"Successful insert",
			db,
			1,
			"test-token",
			time.Now().Add(time.Minute).UTC().Format(time.RFC3339),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: setup reference table
			setupUser()

			ctx := t.Context()
			r := NewRepo(tt.db)
			if err := r.ensureTable(ctx); err != nil {
				t.Fatalf("failed to create table: %v", err)
			}
			gotErr := r.Insert(tt.uID, tt.token, tt.exp)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Insert() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Insert() succeeded unexpectedly")
			}
		})
	}
}

func TestRepo_byID(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		id      int64
		want    *Model
		wantErr bool
	}{
		{
			"Successful session from byID",
			db,
			1,
			&Model{},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: setup reference table
			setupUser()
			r := NewRepo(tt.db)
			r.ensureTable(t.Context())
			exp := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
			r.Insert(1, "test_token", exp)

			got, gotErr := r.byID(tt.id)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("byID() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("byID() succeeded unexpectedly")
			}
			if got.ID != tt.id {
				t.Errorf("byID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRepo_ByUserID(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		uID     int64
		want    *Model
		wantErr bool
	}{
		{
			"Successful session by user id",
			db,
			1,
			&Model{},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: setup reference table
			setupUser()
			r := NewRepo(tt.db)
			r.ensureTable(t.Context())
			exp := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
			r.Insert(1, "", exp)

			got, gotErr := r.ByUserID(tt.uID)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ByUserID() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ByUserID() succeeded unexpectedly")
			}
			if got.UserID != tt.uID {
				t.Errorf("ByUserID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRepo_Expire(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		sID     int64
		wantErr bool
	}{
		{
			"Successful session expire",
			db,
			1,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: setup reference table
			setupUser()
			r := NewRepo(tt.db)
			r.ensureTable(t.Context())
			exp := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
			r.Insert(1, "", exp)

			gotErr := r.Expire(tt.sID)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Expire() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Expire() succeeded unexpectedly")
			}
		})
	}
}
