// Package jf serves the subset of the Jellyfin API that Vault supports, under
// /jf, so Jellyfin clients (e.g. Wholphin) can use Vault as a server.
package jf

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"vault-server/internal/auth"
	"vault-server/internal/models"
	"vault-server/internal/quickconnect"
	"vault-server/internal/settings"
)

const Prefix = "/jf"

type Handler struct {
	Auth         *auth.Service
	Settings     *settings.Store
	QuickConnect *quickconnect.Service
}

// Register adds the routes to g. Paths are lowercase: NormalizePath
// lowercases incoming /jf paths, since Jellyfin routing ignores case.
func (h *Handler) Register(g *gin.RouterGroup) {
	g.Use(auth.Middleware(h.Auth, tokenFromRequest))

	g.GET("/system/info/public", h.publicSystemInfo)
	g.GET("/system/info", requireUser, h.systemInfo)
	g.GET("/system/ping", h.ping)
	g.POST("/system/ping", h.ping)
	g.GET("/branding/configuration", h.branding)

	g.GET("/users/public", h.publicUsers)
	g.POST("/users/authenticatebyname", h.authenticateByName)
	g.POST("/users/authenticatewithquickconnect", h.authenticateWithQuickConnect)
	g.GET("/users/me", requireUser, h.me)
	g.GET("/users/:userId", requireUser, h.user)
	g.POST("/sessions/logout", requireUser, h.logout)

	g.GET("/quickconnect/enabled", h.quickConnectEnabled)
	g.POST("/quickconnect/initiate", h.quickConnectInitiate)
	g.GET("/quickconnect/connect", h.quickConnectConnect)
	g.POST("/quickconnect/authorize", requireUser, h.quickConnectAuthorize)
}

// NormalizePath lowercases the path of /jf requests before routing.
func NormalizePath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if len(p) >= len(Prefix) && strings.EqualFold(p[:len(Prefix)], Prefix) &&
			(len(p) == len(Prefix) || p[len(Prefix)] == '/') {
			r.URL.Path = strings.ToLower(p)
			r.URL.RawPath = ""
		}
		next.ServeHTTP(w, r)
	})
}

// NotFound handles unknown /jf routes. They are logged, since they show which
// endpoints clients still need.
func NotFound(c *gin.Context) {
	log.Printf("jf: unhandled %s %s", c.Request.Method, c.Request.URL.RequestURI())
	c.Status(http.StatusNotFound)
}

func requireUser(c *gin.Context) {
	if auth.CurrentUser(c) == nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.Next()
}

// bindJSON decodes the body regardless of Content-Type; field names match
// case-insensitively, as in ASP.NET.
func bindJSON(c *gin.Context, v any) bool {
	if err := json.NewDecoder(c.Request.Body).Decode(v); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return false
	}
	return true
}

func (h *Handler) publicInfo(c *gin.Context) PublicSystemInfo {
	return PublicSystemInfo{
		LocalAddress:           localAddress(c),
		ServerName:             h.Settings.ServerName(),
		Version:                APIVersion,
		ProductName:            ProductName,
		OperatingSystem:        "",
		ID:                     h.Settings.ServerID(),
		StartupWizardCompleted: h.Settings.Onboarded(),
	}
}

func localAddress(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.Request.Host
	if host == "" {
		if addr, ok := c.Request.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
			host = addr.String()
		}
	}
	return scheme + "://" + host + Prefix
}

func (h *Handler) publicSystemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, h.publicInfo(c))
}

func (h *Handler) systemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, SystemInfo{
		PublicSystemInfo:         h.publicInfo(c),
		CompletedInstallations:   []any{},
		CastReceiverApplications: []any{},
	})
}

func (h *Handler) ping(c *gin.Context) {
	c.JSON(http.StatusOK, ProductName)
}

func (h *Handler) branding(c *gin.Context) {
	c.JSON(http.StatusOK, BrandingOptions{})
}

// publicUsers returns no users: listing them would expose email addresses,
// and an empty list makes clients ask for manual login.
func (h *Handler) publicUsers(c *gin.Context) {
	c.JSON(http.StatusOK, []UserDto{})
}

func (h *Handler) userDto(u *models.User) UserDto {
	return newUserDto(u, h.Settings.ServerID(), h.Settings.ServerName())
}

// issueToken creates a non-expiring session for u and writes the
// AuthenticationResult. Device info from the request's auth header wins over
// fallback.
func (h *Handler) issueToken(c *gin.Context, u *models.User, fallback auth.Device) {
	info := requestAuthInfo(c)
	d := auth.Device{
		Client:     firstNonEmpty(info.Client, fallback.Client, "Unknown"),
		DeviceName: firstNonEmpty(info.Device, fallback.DeviceName, "Unknown"),
		DeviceID:   firstNonEmpty(info.DeviceID, fallback.DeviceID),
		AppVersion: firstNonEmpty(info.Version, fallback.AppVersion),
	}
	token, sess, err := h.Auth.CreateSession(u, d, 0)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	serverID := h.Settings.ServerID()
	c.JSON(http.StatusOK, AuthenticationResult{
		User:        h.userDto(u),
		SessionInfo: newSessionInfo(sess, u, serverID),
		AccessToken: token,
		ServerID:    serverID,
	})
}

type authenticateByNameBody struct {
	Username string `json:"Username"`
	Pw       string `json:"Pw"`
}

func (h *Handler) authenticateByName(c *gin.Context) {
	var body authenticateByNameBody
	if !bindJSON(c, &body) {
		return
	}
	u, err := h.Auth.Authenticate(body.Username, body.Pw)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	h.issueToken(c, u, auth.Device{})
}

func (h *Handler) me(c *gin.Context) {
	c.JSON(http.StatusOK, h.userDto(auth.CurrentUser(c)))
}

func (h *Handler) user(c *gin.Context) {
	id, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	u, err := h.Auth.GetUser(id.String())
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	c.JSON(http.StatusOK, h.userDto(u))
}

func (h *Handler) logout(c *gin.Context) {
	if err := h.Auth.RevokeSession(auth.CurrentSession(c).ID); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) quickConnectEnabled(c *gin.Context) {
	c.JSON(http.StatusOK, true)
}

func toQuickConnectResult(r quickconnect.Request) QuickConnectResult {
	return QuickConnectResult{
		Authenticated: r.Authenticated,
		Secret:        r.Secret,
		Code:          r.Code,
		DeviceID:      r.Device.DeviceID,
		DeviceName:    r.Device.DeviceName,
		AppName:       r.Device.Client,
		AppVersion:    r.Device.AppVersion,
		DateAdded:     r.CreatedAt,
	}
}

func (h *Handler) quickConnectInitiate(c *gin.Context) {
	info := requestAuthInfo(c)
	r, err := h.QuickConnect.Initiate(quickconnect.Device{
		Client:     info.Client,
		DeviceName: info.Device,
		DeviceID:   info.DeviceID,
		AppVersion: info.Version,
	})
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, toQuickConnectResult(r))
}

func (h *Handler) quickConnectConnect(c *gin.Context) {
	r, err := h.QuickConnect.Get(query(c, "secret"))
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	c.JSON(http.StatusOK, toQuickConnectResult(r))
}

func (h *Handler) quickConnectAuthorize(c *gin.Context) {
	cur := auth.CurrentUser(c)
	userID := cur.ID
	if raw := query(c, "userId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		if id.String() != cur.ID && !cur.IsAdmin {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		userID = id.String()
	}
	err := h.QuickConnect.Authorize(query(c, "code"), userID)
	if errors.Is(err, quickconnect.ErrNotFound) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, true)
}

type quickConnectBody struct {
	Secret string `json:"Secret"`
}

func (h *Handler) authenticateWithQuickConnect(c *gin.Context) {
	var body quickConnectBody
	if !bindJSON(c, &body) {
		return
	}
	r, err := h.QuickConnect.Redeem(body.Secret)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	u, err := h.Auth.GetUser(r.UserID)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	h.issueToken(c, u, auth.Device{
		Client:     r.Device.Client,
		DeviceName: r.Device.DeviceName,
		DeviceID:   r.Device.DeviceID,
		AppVersion: r.Device.AppVersion,
	})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
