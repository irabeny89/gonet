package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type TestLogger struct{}

func (tl TestLogger) Info(msg string, args ...any)  {}
func (tl TestLogger) Warn(msg string, args ...any)  {}
func (tl TestLogger) Error(msg string, args ...any) {}

func TestLogRequest(t *testing.T) {
	logger := TestLogger{}
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		logger  TestLogger
		next    http.Handler
		wantErr bool
	}{
		{
			name:   "Log request, don't panic",
			logger: logger,
			next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			wantErr: false,
		},
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				err := recover()
				if err != nil && !tt.wantErr {
					t.Errorf("expect LogRequest() not to panic but got %v", err)
				}
			}()
			handler := LogRequest(tt.logger, tt.next)
			rr := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/", nil)
			handler.ServeHTTP(rr, r)
		})
	}
}
