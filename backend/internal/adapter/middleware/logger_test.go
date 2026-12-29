package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

func TestLoggerReportsToSentry(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		status int
		want   sentry.Level // empty when nothing should be reported
	}{
		{http.StatusOK, ""},
		{http.StatusUnauthorized, ""},
		{http.StatusNotFound, ""},
		{http.StatusBadRequest, sentry.LevelWarning},
		{http.StatusForbidden, sentry.LevelWarning},
		{http.StatusTooManyRequests, sentry.LevelWarning},
		{http.StatusInternalServerError, sentry.LevelError},
	}

	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			var got []sentry.Level
			client, err := sentry.NewClient(sentry.ClientOptions{
				BeforeSend: func(e *sentry.Event, _ *sentry.EventHint) *sentry.Event {
					got = append(got, e.Level)
					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			r := gin.New()
			r.Use(func(c *gin.Context) {
				sentrygin.SetHubOnContext(c, sentry.NewHub(client, sentry.NewScope()))
			}, Logger())
			r.GET("/", func(c *gin.Context) { c.Status(tt.status) })
			r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

			if tt.want == "" {
				if len(got) != 0 {
					t.Fatalf("reported %v, want nothing", got)
				}
				return
			}
			if len(got) != 1 || got[0] != tt.want {
				t.Fatalf("reported %v, want [%s]", got, tt.want)
			}
		})
	}
}
