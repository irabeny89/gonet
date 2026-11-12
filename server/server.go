package server

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

var (
	readHeaderTimeout = 3 * time.Second
	readTimeout       = 5 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 30 * time.Second
	maxHeaderBytes    = 1 << 20
)

// Strict returns a pre-configured http.Server with strict security settings to mitigate common web vulnerabilities and attacks.
func Strict() *http.Server {
	return &http.Server{
		// Crucial security infrastructure configurations
		ReadHeaderTimeout: readHeaderTimeout, // Protects against Slowloris attacks
		ReadTimeout:       readTimeout,       // Absolute time window to read the request
		WriteTimeout:      writeTimeout,      // Max time allowed to write the response
		IdleTimeout:       idleTimeout,       // How long to keep a connection alive
		MaxHeaderBytes:    maxHeaderBytes,    // 1 MB limit specifically for HTTP Headers
	}
}

// Run starts the given HTTP server, gracefully shutting it down within the the specified timeout
// upon receiving SIGINT or SIGTERM.
// 
// Pass negative value (e.g -1) as timeout for 10s default.
func Run(srv *http.Server, timeout time.Duration) error {
	errChan := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		if timeout < 0 {
			timeout = 10 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return srv.Close()
		}
		return nil
	}
}

// RunTLS starts the given HTTP server with TLS using the provided certificate and key
// files, gracefully shutting it down with the specified timeout upon receiving SIGINT or
// SIGTERM.
// 
// Pass negative value (e.g -1) as timeout for 10s default.
func RunTLS(srv *http.Server, certFile, keyFile string, timeout time.Duration) error {
	errChan := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		if timeout < 0 {
			timeout = 10 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return srv.Close()
		}
		return nil
	}
}
