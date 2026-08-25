package store

import (
	"os"
	"path/filepath"
)

func (s *Service) Dir() string {
	return s.dir
}

func (s *Service) Persist(key string, data []byte) error {
	s.mu.Lock()
	s.files[key] = append([]byte(nil), data...)
	s.mu.Unlock()
	target := filepath.Join(s.dir, filepath.Base(key))
	temporary := target + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, target)
}

func (s *Service) Load(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.files[key]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), data...), true
}

func (s *Service) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.files))
	for key := range s.files {
		out = append(out, key)
	}
	return out
}

func (s *Service) loadFiles() {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, readErr := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if readErr != nil {
			continue
		}
		s.files[entry.Name()] = data
	}
}
