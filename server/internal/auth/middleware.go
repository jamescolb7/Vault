package auth

import (
	"github.com/gin-gonic/gin"

	"vault-server/internal/models"
)

const (
	ctxUser    = "auth.user"
	ctxSession = "auth.session"
	ctxToken   = "auth.token"
)

// TokenExtractor pulls a raw access token out of a request.
type TokenExtractor func(c *gin.Context) string

// Middleware resolves the request's token, if any, and stores the user and
// session on the context. It never aborts; use a require-middleware for that.
func Middleware(svc *Service, extract TokenExtractor) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extract(c)
		if token == "" {
			c.Next()
			return
		}
		user, sess, err := svc.Resolve(token)
		if err == nil {
			c.Set(ctxUser, user)
			c.Set(ctxSession, sess)
			c.Set(ctxToken, token)
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *models.User {
	if v, ok := c.Get(ctxUser); ok {
		return v.(*models.User)
	}
	return nil
}

func CurrentSession(c *gin.Context) *models.Session {
	if v, ok := c.Get(ctxSession); ok {
		return v.(*models.Session)
	}
	return nil
}

func CurrentToken(c *gin.Context) string {
	return c.GetString(ctxToken)
}
