package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Yukii-1024/RoomFlow/backend/internal/auth"
	"github.com/Yukii-1024/RoomFlow/backend/internal/httpx"
)

type claimsKey struct{}

func requestClaims(r *http.Request, tokens *auth.Manager) (*auth.Claims, error) {
	if claims, ok := r.Context().Value(claimsKey{}).(*auth.Claims); ok {
		return claims, nil
	}
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return nil, httpx.Unauthorized("请先登录")
	}
	claims, err := tokens.Parse(strings.TrimSpace(token))
	if err != nil {
		return nil, httpx.Unauthorized("登录状态已失效，请重新登录")
	}
	return claims, nil
}

// AgentScope runs before routing, so even public write endpoints cannot be
// called using a valid delegated Agent credential. Ordinary anonymous public
// requests keep their existing behavior; protected routes still require Auth.
func AgentScope(tokens *auth.Manager) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				claims, err := requestClaims(r, tokens)
				if err == nil {
					if claims.Scope == auth.AgentReadScope && !auth.AgentReadAllowed(r.Method, r.URL.Path) {
						httpx.WriteError(w, httpx.Forbidden("Agent 凭证仅允许指定的只读查询"))
						return
					}
					r = r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
