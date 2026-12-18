// Package quickconnect implements Jellyfin-style Quick Connect: a device asks
// for a 6-digit code, a logged-in user approves that code from another
// device, and the first device trades its secret for an access token.
package quickconnect

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

const (
	// RequestTTL is how long a request stays valid after it is initiated.
	RequestTTL = 10 * time.Minute
	codeDigits = 6
)

var (
	ErrNotFound      = errors.New("quick connect request not found or expired")
	ErrNotAuthorized = errors.New("quick connect request has not been authorized")
)

type Device struct {
	Client     string
	DeviceName string
	DeviceID   string
	AppVersion string
}

type Request struct {
	Secret        string
	Code          string
	Device        Device
	Authenticated bool
	UserID        string
	CreatedAt     time.Time
	ExpiresAt     time.Time
}

type Service struct {
	mu       sync.Mutex
	bySecret map[string]*Request
	byCode   map[string]*Request
	now      func() time.Time
}

func NewService() *Service {
	return &Service{
		bySecret: map[string]*Request{},
		byCode:   map[string]*Request{},
		now:      time.Now,
	}
}

// Initiate starts a new request for device.
func (s *Service) Initiate(d Device) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked()

	code, err := s.uniqueCodeLocked()
	if err != nil {
		return Request{}, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return Request{}, err
	}
	now := s.now().UTC()
	r := &Request{
		Secret:    hex.EncodeToString(secret),
		Code:      code,
		Device:    d,
		CreatedAt: now,
		ExpiresAt: now.Add(RequestTTL),
	}
	s.bySecret[r.Secret] = r
	s.byCode[r.Code] = r
	return *r, nil
}

// Get returns the current state of the request with secret.
func (s *Service) Get(secret string) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked()
	r, ok := s.bySecret[secret]
	if !ok {
		return Request{}, ErrNotFound
	}
	return *r, nil
}

// Authorize approves the request with code on behalf of userID.
func (s *Service) Authorize(code, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked()
	r, ok := s.byCode[code]
	if !ok {
		return ErrNotFound
	}
	r.Authenticated = true
	r.UserID = userID
	return nil
}

// Redeem consumes an authorized request, returning it. A request can be
// redeemed only once.
func (s *Service) Redeem(secret string) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked()
	r, ok := s.bySecret[secret]
	if !ok {
		return Request{}, ErrNotFound
	}
	if !r.Authenticated {
		return Request{}, ErrNotAuthorized
	}
	s.removeLocked(r)
	return *r, nil
}

func (s *Service) pruneLocked() {
	now := s.now()
	for _, r := range s.bySecret {
		if now.After(r.ExpiresAt) {
			s.removeLocked(r)
		}
	}
}

func (s *Service) removeLocked(r *Request) {
	delete(s.bySecret, r.Secret)
	delete(s.byCode, r.Code)
}

func (s *Service) uniqueCodeLocked() (string, error) {
	max := big.NewInt(1_000_000)
	for range 100 {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		code := fmt.Sprintf("%0*d", codeDigits, n.Int64())
		if _, taken := s.byCode[code]; !taken {
			return code, nil
		}
	}
	return "", errors.New("could not allocate a quick connect code")
}
