package auth

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"vault-server/internal/models"
)

const (
	// WebSessionTTL is how long an idle web session lasts; it slides on use.
	WebSessionTTL = 30 * 24 * time.Hour
	// activityGranularity limits how often LastActivityAt is written.
	activityGranularity = time.Minute

	MinPasswordLength = 8
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrEmailTaken         = errors.New("email is already in use")
)

// Device describes the client a session was issued to.
type Device struct {
	Client     string
	DeviceName string
	DeviceID   string
	AppVersion string
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return errors.New("invalid email address")
	}
	return nil
}

func ValidatePassword(pw string) error {
	if len(pw) < MinPasswordLength {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}

func (s *Service) UserCount() (int64, error) {
	var n int64
	err := s.db.Model(&models.User{}).Count(&n).Error
	return n, err
}

func (s *Service) CreateUser(email, name, password string, isAdmin bool) (*models.User, error) {
	email = NormalizeEmail(email)
	name = strings.TrimSpace(name)
	if err := ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := ValidatePassword(password); err != nil {
		return nil, err
	}
	if name == "" {
		name = strings.SplitN(email, "@", 2)[0]
	}

	var existing int64
	if err := s.db.Model(&models.User{}).Where("email = ?", email).Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrEmailTaken
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &models.User{
		ID:           uuid.NewString(),
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		IsAdmin:      isAdmin,
	}
	if err := s.db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) GetUser(id string) (*models.User, error) {
	var u models.User
	if err := s.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// Authenticate checks an email/password pair and records the login time.
func (s *Service) Authenticate(email, password string) (*models.User, error) {
	var u models.User
	err := s.db.First(&u, "email = ?", NormalizeEmail(email)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		CheckPassword(dummyHash, password)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if !CheckPassword(u.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}
	return &u, nil
}

// CreateSession issues a token for user. ttl of 0 means the session never
// expires (used for Jellyfin clients). For non-expiring sessions, earlier
// tokens of the same user and device are revoked, as Jellyfin does.
func (s *Service) CreateSession(u *models.User, d Device, ttl time.Duration) (string, *models.Session, error) {
	now := time.Now().UTC()
	token := NewToken()
	sess := &models.Session{
		ID:             uuid.NewString(),
		TokenHash:      HashToken(token),
		UserID:         u.ID,
		Client:         d.Client,
		DeviceName:     d.DeviceName,
		DeviceID:       d.DeviceID,
		AppVersion:     d.AppVersion,
		CreatedAt:      now,
		LastActivityAt: now,
	}
	if ttl > 0 {
		exp := now.Add(ttl)
		sess.ExpiresAt = &exp
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if ttl == 0 && d.DeviceID != "" {
			if err := tx.Where("user_id = ? AND device_id = ? AND expires_at IS NULL", u.ID, d.DeviceID).
				Delete(&models.Session{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(sess).Error; err != nil {
			return err
		}
		u.LastLoginAt = &now
		u.LastActivityAt = &now
		return tx.Model(u).Updates(map[string]any{"last_login_at": now, "last_activity_at": now}).Error
	})
	if err != nil {
		return "", nil, err
	}
	return token, sess, nil
}

// Resolve looks up the session for token, enforcing expiry and recording activity.
func (s *Service) Resolve(token string) (*models.User, *models.Session, error) {
	if token == "" {
		return nil, nil, ErrInvalidToken
	}
	var sess models.Session
	err := s.db.Preload("User").First(&sess, "token_hash = ?", HashToken(token)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, ErrInvalidToken
	}
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	if sess.ExpiresAt != nil && now.After(*sess.ExpiresAt) {
		s.db.Delete(&sess)
		return nil, nil, ErrInvalidToken
	}

	if now.Sub(sess.LastActivityAt) > activityGranularity {
		updates := map[string]any{"last_activity_at": now}
		if sess.ExpiresAt != nil {
			exp := now.Add(WebSessionTTL)
			updates["expires_at"] = exp
			sess.ExpiresAt = &exp
		}
		s.db.Model(&sess).Updates(updates)
		s.db.Model(&sess.User).Update("last_activity_at", now)
		sess.LastActivityAt = now
		sess.User.LastActivityAt = &now
	}
	return &sess.User, &sess, nil
}

func (s *Service) RevokeSession(id string) error {
	return s.db.Delete(&models.Session{}, "id = ?", id).Error
}
