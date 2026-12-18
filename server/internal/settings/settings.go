package settings

import (
	"errors"
	"strings"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vault-server/internal/models"
)

const (
	keyServerID   = "server_id"
	keyServerName = "server_name"
	keyOnboarded  = "onboarded"

	DefaultServerName = "Vault"
)

// Store is a small cached key/value store on top of the settings table.
type Store struct {
	db    *gorm.DB
	mu    sync.RWMutex
	cache map[string]string
}

func New(db *gorm.DB) (*Store, error) {
	s := &Store{db: db, cache: map[string]string{}}
	var rows []models.Setting
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		s.cache[r.Key] = r.Value
	}
	if s.get(keyServerID) == "" {
		if err := s.set(keyServerID, strings.ReplaceAll(uuid.NewString(), "-", "")); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache[key]
}

func (s *Store) set(key, value string) error {
	err := s.db.Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&models.Setting{Key: key, Value: value}).Error
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cache[key] = value
	s.mu.Unlock()
	return nil
}

// ServerID is a stable 32-char hex id, generated on first run.
func (s *Store) ServerID() string { return s.get(keyServerID) }

func (s *Store) ServerName() string {
	if v := s.get(keyServerName); v != "" {
		return v
	}
	return DefaultServerName
}

func (s *Store) SetServerName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("server name is required")
	}
	return s.set(keyServerName, name)
}

func (s *Store) Onboarded() bool { return s.get(keyOnboarded) == "true" }

func (s *Store) SetOnboarded() error { return s.set(keyOnboarded, "true") }
