// Package server wires the HTTP routes together.
package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vault-server/internal/api"
	"vault-server/internal/auth"
	"vault-server/internal/jf"
	"vault-server/internal/quickconnect"
	"vault-server/internal/settings"
	"vault-server/internal/web"
)

type Server struct {
	DB           *gorm.DB
	Settings     *settings.Store
	Auth         *auth.Service
	QuickConnect *quickconnect.Service
}

// New builds the services on top of db.
func New(db *gorm.DB) (*Server, error) {
	st, err := settings.New(db)
	if err != nil {
		return nil, err
	}
	return &Server{
		DB:           db,
		Settings:     st,
		Auth:         auth.NewService(db),
		QuickConnect: quickconnect.NewService(),
	}, nil
}

// Handler returns the root HTTP handler:
//
//	/api/*  Vault web UI API
//	/jf/*   Jellyfin-compatible API
//	/*      the web UI
func (s *Server) Handler() http.Handler {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	(&api.Handler{Auth: s.Auth, Settings: s.Settings, QuickConnect: s.QuickConnect}).
		Register(r.Group("/api"))
	(&jf.Handler{Auth: s.Auth, Settings: s.Settings, QuickConnect: s.QuickConnect}).
		Register(r.Group(jf.Prefix))

	spa := web.Handler()
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		switch {
		case hasSegmentPrefix(p, "/api"):
			api.NotFound(c)
		case hasSegmentPrefix(p, jf.Prefix):
			jf.NotFound(c)
		default:
			spa.ServeHTTP(c.Writer, c.Request)
		}
	})

	return jf.NormalizePath(r)
}

func hasSegmentPrefix(p, prefix string) bool {
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}
