package quickconnect

import (
	"errors"
	"regexp"
	"testing"
	"time"
)

func TestFlow(t *testing.T) {
	s := NewService()
	r, err := s.Initiate(Device{Client: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d{6}$`).MatchString(r.Code) {
		t.Fatalf("code %q is not 6 digits", r.Code)
	}

	if _, err := s.Redeem(r.Secret); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("redeem before authorize: got %v", err)
	}
	if err := s.Authorize("not-a-code", "u1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("authorize bad code: got %v", err)
	}
	if err := s.Authorize(r.Code, "u1"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(r.Secret)
	if err != nil || !got.Authenticated {
		t.Fatalf("get after authorize: %+v %v", got, err)
	}
	red, err := s.Redeem(r.Secret)
	if err != nil || red.UserID != "u1" {
		t.Fatalf("redeem: %+v %v", red, err)
	}
	if _, err := s.Redeem(r.Secret); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second redeem: got %v", err)
	}
}

func TestExpiry(t *testing.T) {
	s := NewService()
	now := time.Now()
	s.now = func() time.Time { return now }
	r, _ := s.Initiate(Device{})
	now = now.Add(RequestTTL + time.Second)
	if _, err := s.Get(r.Secret); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected expiry, got %v", err)
	}
}
