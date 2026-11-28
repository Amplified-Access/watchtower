// Package main is the entry point for the Watchtower API.
//
//	@title			Watchtower API
//	@version		1.0
//	@description	Amplified Access Watchtower — incident reporting and monitoring platform API.
//
//	@contact.name	Amplified Access
//
//	@host		localhost:8080
//	@BasePath	/api/v1
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Bearer token obtained from authentication. Format: "Bearer <token>"
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	posthogotel "github.com/posthog/posthog-go/otel/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	_ "backend/docs"
	"backend/internal/bootstrap"
	"backend/internal/server"
)

func setupAIObservability(ctx context.Context) *sdktrace.TracerProvider {
	token := strings.TrimSpace(os.Getenv("POSTHOG_API_KEY"))
	host := strings.TrimSpace(os.Getenv("POSTHOG_HOST"))
	if token == "" || host == "" {
		if os.Getenv("APP_ENV") != "production" {
			if token == "" {
				slog.Warn("POSTHOG_API_KEY variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once POSTHOG_API_KEY is configured")
			}
			if host == "" {
				slog.Warn("POSTHOG_HOST variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once POSTHOG_HOST is configured")
			}
		}
		return nil
	}

	processor, err := posthogotel.NewSpanProcessor(ctx, token, posthogotel.WithHost(host))
	if err != nil {
		slog.Warn("PostHog AI Observability is unavailable", "error", err)
		return nil
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(sdkresource.NewWithAttributes("", attribute.String("service.name", "watchtower-api"))),
		sdktrace.WithSpanProcessor(processor),
	)
	otel.SetTracerProvider(provider)
	return provider
}

func gracefulShutdown(apiServer *http.Server, tracerProvider *sdktrace.TracerProvider, done chan bool) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	fmt.Println()
	fmt.Println("  ♻️   Shutting down gracefully...")
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(ctx); err != nil {
		fmt.Printf("  ❌  Forced shutdown: %v\n", err)
	}
	if tracerProvider != nil {
		if err := tracerProvider.Shutdown(ctx); err != nil {
			slog.Warn("PostHog AI Observability shutdown failed", "error", err)
		}
	}

	fmt.Println("  ✅  Shutdown complete")
	done <- true
}

func main() {
	svc := bootstrap.Run()
	tracerProvider := setupAIObservability(context.Background())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("  ♻️   Starting HTTP server on :%s...\n", port)
	srv := server.NewServer(svc.DB, svc.Redis)

	done := make(chan bool, 1)
	go gracefulShutdown(srv, tracerProvider, done)

	fmt.Printf("  ✅  Server started on :%s\n", port)
	fmt.Println()
	fmt.Println("  🚀  Watchtower is live — press Ctrl+C to stop")
	fmt.Println()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("  ❌  Server error: %s\n", err)
		os.Exit(1)
	}

	<-done
}
