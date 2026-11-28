// Package gemini wraps the Google Generative AI embeddings endpoint.
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// EmbeddingModel must stay the model the stored knowledge-base vectors were
// made with, or query vectors won't be comparable with them. Changing it
// means re-embedding every row (`go run ./cmd/reembed`).
//
// text-embedding-004 was retired by Google (404 from embedContent) and
// replaced here in September 2026.
const EmbeddingModel = "gemini-embedding-2"

// EmbeddingDimensions keeps vectors at the width of the `embeddings.embedding`
// column. gemini-embedding-2 returns normalised vectors at this size, so
// cosine similarity needs no rescaling.
const EmbeddingDimensions = 768

const embedURL = "https://generativelanguage.googleapis.com/v1beta/models/" + EmbeddingModel + ":embedContent"

// ErrNotConfigured means GOOGLE_GENERATIVE_AI_API_KEY isn't set.
var ErrNotConfigured = errors.New("gemini: GOOGLE_GENERATIVE_AI_API_KEY is not set")

var aiSessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_~.()!'|:-]+$`)

type aiSessionIDContextKey struct{}

// WithAISessionID carries the chat session across the Next-to-Go tool request.
// Invalid externally supplied identifiers are ignored rather than captured.
func WithAISessionID(ctx context.Context, sessionID string) context.Context {
	if !aiSessionIDPattern.MatchString(sessionID) {
		return ctx
	}
	return context.WithValue(ctx, aiSessionIDContextKey{}, sessionID)
}

func aiSessionID(ctx context.Context) string {
	sessionID, _ := ctx.Value(aiSessionIDContextKey{}).(string)
	return sessionID
}

type Client struct {
	apiKey string
	http   *http.Client
	url    string
}

// New reads the API key from the environment. A missing key doesn't fail
// here, only when Embed is called, so the server still starts without it.
func New() *Client {
	return &Client{
		apiKey: os.Getenv("GOOGLE_GENERATIVE_AI_API_KEY"),
		http:   &http.Client{Timeout: 10 * time.Second},
		url:    embedURL,
	}
}

type embedRequest struct {
	Model   string `json:"model"`
	Content struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"content"`
	OutputDimensionality int `json:"outputDimensionality"`
}

type embedResponse struct {
	Embedding struct {
		Values []float32 `json:"values"`
	} `json:"embedding"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Embed returns the embedding vector for text.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	if c.apiKey == "" {
		return nil, ErrNotConfigured
	}

	var reqBody embedRequest
	reqBody.Model = "models/" + EmbeddingModel
	reqBody.Content.Parts = []struct {
		Text string `json:"text"`
	}{{Text: text}}
	reqBody.OutputDimensionality = EmbeddingDimensions
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	_, span := otel.Tracer("watchtower/gemini").Start(ctx, "gen_ai.embeddings")
	defer span.End()
	span.SetAttributes(
		attribute.String("gen_ai.operation.name", "embeddings"),
		attribute.String("gen_ai.provider.name", "google"),
		attribute.String("gen_ai.request.model", EmbeddingModel),
		attribute.String("gen_ai.input.messages", string(payload)),
		attribute.String("server.address", "generativelanguage.googleapis.com"),
	)
	if sessionID := aiSessionID(ctx); sessionID != "" {
		span.SetAttributes(attribute.String("gen_ai.conversation.id", sessionID))
	}
	recordError := func(err error) error {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return nil, recordError(err)
	}
	req.Header.Set("Content-Type", "application/json")
	// Header rather than ?key=, so the key never lands in request logs.
	req.Header.Set("x-goog-api-key", c.apiKey)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, recordError(fmt.Errorf("gemini: embed request: %w", err))
	}
	defer res.Body.Close()

	var body embedResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, recordError(fmt.Errorf("gemini: decode response (status %d): %w", res.StatusCode, err))
	}
	if res.StatusCode != http.StatusOK {
		msg := res.Status
		if body.Error != nil && body.Error.Message != "" {
			msg = body.Error.Message
		}
		return nil, recordError(fmt.Errorf("gemini: embed failed: %s", msg))
	}
	if len(body.Embedding.Values) != EmbeddingDimensions {
		return nil, recordError(fmt.Errorf("gemini: want %d dimensions, got %d", EmbeddingDimensions, len(body.Embedding.Values)))
	}
	span.SetAttributes(attribute.String("gen_ai.response.model", EmbeddingModel))
	return body.Embedding.Values, nil
}
