package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"vault-server/internal/auth"
	"vault-server/internal/quickconnect"
)

func (h *Handler) status(c *gin.Context) {
	n, err := h.Auth.UserCount()
	if err != nil {
		fail(c, http.StatusInternalServerError, "database error")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"onboarded":  h.Settings.Onboarded(),
		"hasAdmin":   n > 0,
		"serverName": h.Settings.ServerName(),
	})
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) login(c *gin.Context) {
	var body loginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	u, err := h.Auth.Authenticate(body.Email, body.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		fail(c, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		fail(c, http.StatusInternalServerError, "login failed")
		return
	}
	if err := h.startWebSession(c, u); err != nil {
		fail(c, http.StatusInternalServerError, "login failed")
		return
	}
	c.JSON(http.StatusOK, toUserJSON(u))
}

func (h *Handler) logout(c *gin.Context) {
	if s := auth.CurrentSession(c); s != nil {
		if err := h.Auth.RevokeSession(s.ID); err != nil {
			fail(c, http.StatusInternalServerError, "logout failed")
			return
		}
	}
	setSessionCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	c.JSON(http.StatusOK, toUserJSON(auth.CurrentUser(c)))
}

type onboardAdminBody struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) onboardAdmin(c *gin.Context) {
	var body onboardAdminBody
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}

	h.onboardMu.Lock()
	defer h.onboardMu.Unlock()

	if h.Settings.Onboarded() {
		fail(c, http.StatusConflict, "server is already set up")
		return
	}
	n, err := h.Auth.UserCount()
	if err != nil {
		fail(c, http.StatusInternalServerError, "database error")
		return
	}
	if n > 0 {
		fail(c, http.StatusConflict, "an admin account already exists")
		return
	}

	u, err := h.Auth.CreateUser(body.Email, body.Name, body.Password, true)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.startWebSession(c, u); err != nil {
		fail(c, http.StatusInternalServerError, "could not start session")
		return
	}
	c.JSON(http.StatusCreated, toUserJSON(u))
}

type onboardCompleteBody struct {
	ServerName string `json:"serverName"`
}

func (h *Handler) onboardComplete(c *gin.Context) {
	var body onboardCompleteBody
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}

	h.onboardMu.Lock()
	defer h.onboardMu.Unlock()

	if h.Settings.Onboarded() {
		fail(c, http.StatusConflict, "server is already set up")
		return
	}
	if err := h.Settings.SetServerName(body.ServerName); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.Settings.SetOnboarded(); err != nil {
		fail(c, http.StatusInternalServerError, "could not save settings")
		return
	}
	h.status(c)
}

type quickConnectBody struct {
	Code string `json:"code"`
}

func (h *Handler) quickConnectAuthorize(c *gin.Context) {
	var body quickConnectBody
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	err := h.QuickConnect.Authorize(strings.TrimSpace(body.Code), auth.CurrentUser(c).ID)
	if errors.Is(err, quickconnect.ErrNotFound) {
		fail(c, http.StatusNotFound, "unknown or expired code")
		return
	}
	if err != nil {
		fail(c, http.StatusInternalServerError, "could not authorize")
		return
	}
	c.Status(http.StatusNoContent)
}
