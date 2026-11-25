package user

import (
	"testing"
	"time"

	"github.com/irabeny89/gosqlitex/v2"
)

var db, err = gosqlitex.MemoryDB()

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
			ur := NewRepo(tt.db)
			gotErr := ur.ensureTable(t.Context())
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

func TestRepo_Insert(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		email   string
		code    string
		role    string
		exp     string
		wantErr bool
	}{
		{
			"Successful insert",
			db,
			"a@b.c",
			"7357C0d3",
			"user",
			time.Now().Add(time.Minute).UTC().Format(time.RFC3339),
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
			gotErr := r.insert(tt.email, tt.code, tt.role, tt.exp)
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

func TestRepo_byEmail(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		email   string
		want    *Model
		wantErr bool
	}{
		{
			"Successful by email",
			db,
			"a@b.c",
			&Model{},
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
			exp := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
			gotErr := r.insert(tt.email, "test_code", "user", exp)
			got, gotErr := r.byEmail(tt.email)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("byEmail() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("byEmail() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got.Email != tt.email {
				t.Errorf("byEmail() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRepo_updateAccess(t *testing.T) {
	testID := int64(1)
	testCode := "123abc"
	exp := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
	
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		db DBQuerier
		// Named input parameters for target function.
		id      int64
		c       string
		e       string
		wantErr bool
	}{
		{
			"Successful code & expiry update",
			db,
			testID,
			testCode,
			exp,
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
			ur := NewRepo(tt.db)
			if err := r.insert("", "", "", exp); err != nil {
				t.Fatalf("failed to insert auth user: %v", err)
			}

			gotErr := ur.updateAccess(tt.id, tt.c, tt.e)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("updateAccess() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("updateAccess() succeeded unexpectedly")
			}
		})
	}
}
