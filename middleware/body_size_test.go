package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irabeny89/gonet/helper"
)

//	func JSONHandler(errLog *slog.Logger, errRes any, handle func(w http.ResponseWriter, r *http.Request, data T)) http.HandlerFunc {
//		return func(w http.ResponseWriter, r *http.Request) {
//			var payload T
//
//			// Attempt to decode the body (which triggers the MaxBytesReader check)
//			err := json.NewDecoder(r.Body).Decode(&payload)
//			if err != nil {
//				var maxBytesErr *http.MaxBytesError
//				if errors.As(err, &maxBytesErr) {
//					if errLog != nil {
//						errLog.Error("request body exceeded size limit", "limit_bytes", maxBytesErr.Limit, "error", err)
//					}
//					helper.EncodeJSONResponse(errLog, w, http.StatusRequestEntityTooLarge, errRes)
//					return
//				}
//
//				// Handle regular malformed JSON requests
//				if errLog != nil {
//					errLog.Warn("malformed json payload", "error", err)
//				}
//				helper.EncodeJSONResponse(errLog, w, http.StatusBadRequest, map[string]string{"error": "invalid json format"})
//				return
//			}
//
//			// Validation passed, forward to business logic
//			handle(w, r, payload)
//		}
//	}

type BodyType int

const (
	bodyTypeJSON BodyType = iota
	bodyTypeForm
	bodyTypeMultipart
)
const (
	jsonFormLimit  = 15
	multipartLimit = 75
	boundary       = "boundary"
)

func TestBodySize(t *testing.T) {
	type JSONStruct struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name           string
		body           string
		bodyType       BodyType
		expectedStatus int
	}{
		// JSON
		{
			name:           "Valid Small JSON Payload",
			body:           `{"name":"Go"}`, // 13 bytes -> Fits within 15 byte limit
			bodyType:       bodyTypeJSON,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Oversized JSON Payload",
			body:           `{"name":"Gopher-Over-Limit"}`, // 29 bytes -> Exceeds 15 byte limit
			bodyType:       bodyTypeJSON,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		// application/x-www-form-urlencoded
		{
			name:           "Valid Small Form Payload",
			body:           `name=Go`, // 7 bytes -> Fits within 15 byte limit
			bodyType:       bodyTypeForm,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Oversized Form Payload",
			body:           `name=Gopher-Over-Limit`, // 23 bytes -> Exceeds 15 byte limit
			bodyType:       bodyTypeForm,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		// multipart/form-data
		{
			name: "Valid Small Multipart Payload",
			// Total bytes read by NextPart() will be small
			body:           fmt.Sprintf("--%s\r\nContent-Disposition: form-data; name=\"file\"\r\n\r\nGo\r\n--%s--\r\n", boundary, boundary),
			bodyType:       bodyTypeMultipart,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Oversized Multipart Payload",
			body:           fmt.Sprintf("--%s\r\nContent-Disposition: form-data; name=\"file\"\r\n\r\nGopher-Over-Limit-Long-Payload\r\n--%s--\r\n", boundary, boundary),
			bodyType:       bodyTypeMultipart,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
	}

	handler := func(bt BodyType) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var err error
			switch bt {
			case bodyTypeForm:
				err = r.ParseForm()
			case bodyTypeJSON:
				err = json.NewDecoder(r.Body).Decode(&struct{}{})
			case bodyTypeMultipart:
				var mr *multipart.Reader
				mr, err = r.MultipartReader()
				if err == nil {
					var part *multipart.Part
					part, err = mr.NextPart()
					if err == nil {
						// You MUST read the part's body to force MaxBytesReader to see the oversized payload
						_, err = io.ReadAll(part)
					}
				}
			}
			if err != nil {
				var maxBytesErr *http.MaxBytesError
				if errors.As(err, &maxBytesErr) {
					helper.EncodeJSONResponse(nil, w, http.StatusRequestEntityTooLarge, &struct{}{})
					return
				}
				// Handle regular malformed JSON requests
				helper.EncodeJSONResponse(nil, w, http.StatusBadRequest, &struct{}{})
				return
			}
		}
	}

	for _, tt := range tests {
		t.Logf("body size: %d", len(tt.body))
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rr := httptest.NewRecorder()

			switch tt.bodyType {
			case bodyTypeForm:
				req.Header.Set("content-type", "application/x-www-form-urlencoded")
				BodySize(jsonFormLimit, handler(tt.bodyType)).ServeHTTP(rr, req)
			case bodyTypeJSON:
				req.Header.Set("content-type", "application/json")
				BodySize(jsonFormLimit, handler(tt.bodyType)).ServeHTTP(rr, req)
			case bodyTypeMultipart:
				req.Header.Set("Content-Type", fmt.Sprintf("multipart/form-data; boundary=%s", boundary))
				BodySize(multipartLimit, handler(tt.bodyType)).ServeHTTP(rr, req)
			}

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}
