package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimitAddress(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		railway = "100.64.0.2" // the hop that connects to the container
		edge    = "198.51.100.1"
		visitor = "203.0.113.7"
	)

	tests := []struct {
		name    string
		secret  string
		headers map[string]string
		want    string
	}{
		{"direct connection", "s3cret", nil, railway},
		{"address set by Railway", "s3cret", map[string]string{"X-Real-IP": edge}, edge},
		{"forged proxy headers", "s3cret", map[string]string{
			"X-Real-IP": edge, "X-Forwarded-For": visitor, "CF-Connecting-IP": visitor,
		}, edge},
		{"forged X-Forwarded-For alone", "s3cret", map[string]string{"X-Forwarded-For": visitor}, railway},
		{"vouched for by Next", "s3cret", map[string]string{
			"X-Real-IP": edge, "X-Visitor-IP": visitor, "X-Visitor-Secret": "s3cret",
		}, visitor},
		{"wrong secret", "s3cret", map[string]string{
			"X-Real-IP": edge, "X-Visitor-IP": visitor, "X-Visitor-Secret": "guess",
		}, edge},
		{"no secret sent", "s3cret", map[string]string{"X-Real-IP": edge, "X-Visitor-IP": visitor}, edge},
		{"no secret configured", "", map[string]string{
			"X-Real-IP": edge, "X-Visitor-IP": visitor, "X-Visitor-Secret": "",
		}, edge},
		{"not an address", "s3cret", map[string]string{
			"X-Real-IP": edge, "X-Visitor-IP": "nonsense", "X-Visitor-Secret": "s3cret",
		}, edge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			if err := TrustClientIP(r); err != nil {
				t.Fatal(err)
			}
			r.Use(VisitorIP(tt.secret))

			var got string
			var left http.Header
			r.GET("/", func(c *gin.Context) {
				got = StrictIPKey(c)
				left = c.Request.Header
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = railway + ":1234"
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			r.ServeHTTP(httptest.NewRecorder(), req)

			if got != "strict:"+tt.want {
				t.Errorf("key = %q, want %q", got, "strict:"+tt.want)
			}
			if left.Get(visitorIPHeader) != "" || left.Get(visitorSecretHeader) != "" {
				t.Error("visitor headers were left on the request")
			}
		})
	}
}
