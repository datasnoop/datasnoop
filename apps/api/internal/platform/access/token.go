// Package access protects HTTP reads with the operator's query token.
package access

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// RequireToken passes a request to next only when it carries exactly one
// "Authorization: Bearer <token>" header with the expected token.
func RequireToken(token string, next http.Handler) http.Handler {
	// Comparing digests hides the length of the expected token.
	expected := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if values := request.Header.Values("Authorization"); len(values) == 1 {
			scheme, credential, _ := strings.Cut(values[0], " ")
			received := sha256.Sum256([]byte(credential))
			if strings.EqualFold(scheme, "Bearer") && subtle.ConstantTimeCompare(received[:], expected[:]) == 1 {
				next.ServeHTTP(writer, request)
				return
			}
		}
		writer.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(writer, "a valid DataSnoop query token is required", http.StatusUnauthorized)
	})
}
