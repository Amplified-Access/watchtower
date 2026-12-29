package middleware

import (
	"crypto/subtle"
	"net/netip"

	"github.com/gin-gonic/gin"
)

const (
	visitorIPHeader     = "X-Visitor-IP"
	visitorSecretHeader = "X-Visitor-Secret"

	visitorIPContextKey = "visitorIP"
)

// TrustClientIP makes c.ClientIP() the address that connected to our edge.
// Railway sets X-Real-IP itself, replacing any copy the caller sent, and takes
// it from Cloudflare's CF-Connecting-IP only when Cloudflare made the
// connection. Neither CF-Connecting-IP nor X-Forwarded-For is safe to read
// here: the first arrives unchecked, the second held Cloudflare's address.
func TrustClientIP(r *gin.Engine) error {
	r.TrustedPlatform = "X-Real-IP"
	return r.SetTrustedProxies(nil)
}

// VisitorIP accepts the visitor's address from our Next.js server, which calls
// the API on visitors' behalf and would otherwise pool them all under its own
// address. The caller must prove itself with the shared secret; without one
// configured, the header is ignored.
//
// It must run before sentrygin: both headers are removed from the request so
// that neither the secret nor a reporter's address ends up in an event.
func VisitorIP(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.GetHeader(visitorIPHeader)
		got := c.GetHeader(visitorSecretHeader)
		c.Request.Header.Del(visitorIPHeader)
		c.Request.Header.Del(visitorSecretHeader)

		if secret != "" && subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1 {
			if addr, err := netip.ParseAddr(ip); err == nil {
				c.Set(visitorIPContextKey, addr.Unmap().String())
			}
		}
		c.Next()
	}
}

// visitorIP is the address to rate limit by: the visitor our Next.js server
// vouched for, or else whoever connected.
func visitorIP(c *gin.Context) string {
	if ip := c.GetString(visitorIPContextKey); ip != "" {
		return ip
	}
	return c.ClientIP()
}
