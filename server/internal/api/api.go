// Package api serves the routes used by Vault's own web UI, under /api.
package api

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"vault-server/internal/auth"
	"vault-server/internal/models"
	"vault-server/internal/quickconnect"
	"vault-server/internal/settings"
)

const SessionCookie = "vault_session"

type Handler struct {
	Auth         *auth.Service
	Settings     *settings.Store
	QuickConnect *quickconnect.Service

	// onboardMu serialises onboarding so two requests can't both create the
	// first admin.
	onboardMu sync.Mutex
}

func (h *Handler) Register(g *gin.RouterGroup) {
	g.Use(auth.Middleware(h.Auth, cookieToken))

	g.GET("/system/status", h.status)

	g.POST("/auth/login", h.login)
	g.POST("/auth/logout", requireUser, h.logout)
	g.GET("/auth/me", requireUser, h.me)

	g.POST("/onboard/admin", h.onboardAdmin)
	g.POST("/onboard/complete", requireAdmin, h.onboardComplete)

	g.POST("/quickconnect/authorize", requireUser, h.quickConnectAuthorize)
}

// NotFound handles unknown /api routes.
func NotFound(c *gin.Context) {
	fail(c, http.StatusNotFound, "not found")
}

func cookieToken(c *gin.Context) string {
	v, _ := c.Cookie(SessionCookie)
	return v
}

func requireUser(c *gin.Context) {
	if auth.CurrentUser(c) == nil {
		fail(c, http.StatusUnauthorized, "not logged in")
		return
	}
	c.Next()
}

func requireAdmin(c *gin.Context) {
	u := auth.CurrentUser(c)
	if u == nil {
		fail(c, http.StatusUnauthorized, "not logged in")
		return
	}
	if !u.IsAdmin {
		fail(c, http.StatusForbidden, "admin only")
		return
	}
	c.Next()
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

type userJSON struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	IsAdmin bool   `json:"isAdmin"`
}

func toUserJSON(u *models.User) userJSON {
	return userJSON{ID: u.ID, Email: u.Email, Name: u.Name, IsAdmin: u.IsAdmin}
}

// startWebSession issues a cookie session for u.
func (h *Handler) startWebSession(c *gin.Context, u *models.User) error {
	ua := c.Request.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	token, _, err := h.Auth.CreateSession(u, auth.Device{
		Client:     "Vault Web",
		DeviceName: ua,
	}, auth.WebSessionTTL)
	if err != nil {
		return err
	}
	setSessionCookie(c, token, int(auth.WebSessionTTL.Seconds()))
	return nil
}

func setSessionCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     SessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}
