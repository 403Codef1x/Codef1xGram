// Package store отвечает за атомарное хранение состояния в JSON-файле.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/codef1x/Codef1xGram/core/model"
)

// Store — потокобезопасное хранилище состояния.
type Store struct {
	mu    sync.RWMutex
	path  string
	state model.State
}

// Open читает состояние из path. Отсутствующий файл создаётся, битый —
// переименовывается в .corrupt и заменяется пустым состоянием.
func Open(path string) (*Store, error) {
	s := &Store{path: path, state: model.NewState()}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, s.saveLocked()
		}
		return nil, err
	}

	if err := json.Unmarshal(data, &s.state); err != nil {
		_ = os.Rename(path, path+".corrupt")
		s.state = model.NewState()
		return s, s.saveLocked()
	}

	s.normalizeLocked()
	return s, nil
}

// Snapshot возвращает копию состояния, безопасную для чтения снаружи.
func (s *Store) Snapshot() model.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cloneLocked()
}

// Update применяет изменение к копии состояния и сохраняет результат.
// Если fn вернул ошибку, состояние не меняется.
func (s *Store) Update(fn func(*model.State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.cloneLocked()
	if err := fn(&next); err != nil {
		return err
	}

	s.state = next
	s.normalizeLocked()
	return s.saveLocked()
}

func (s *Store) normalizeLocked() {
	if s.state.Servers == nil {
		s.state.Servers = []model.Server{}
	}
	if s.state.Subscriptions == nil {
		s.state.Subscriptions = []model.Subscription{}
	}
	if s.state.Settings == nil {
		s.state.Settings = map[string]string{}
	}
	if s.state.Version == 0 {
		s.state.Version = 1
	}
}

func (s *Store) cloneLocked() model.State {
	out := s.state
	out.Servers = append([]model.Server(nil), s.state.Servers...)
	out.Subscriptions = append([]model.Subscription(nil), s.state.Subscriptions...)
	out.Settings = make(map[string]string, len(s.state.Settings))
	for k, v := range s.state.Settings {
		out.Settings[k] = v
	}
	return out
}

func (s *Store) saveLocked() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
