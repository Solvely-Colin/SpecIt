package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	path string
}

func NewStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("auth store: failed to resolve user config directory: %w", err)
	}

	dir := filepath.Join(configDir, "specit")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("auth store: failed to create config directory: %w", err)
	}

	return &Store{path: filepath.Join(dir, "auth.json")}, nil
}

func (s *Store) Load(id ProviderID) (*Credential, error) {
	all, err := s.readFile()
	if err != nil {
		return nil, err
	}

	cred, ok := all[id]
	if !ok {
		return nil, nil
	}

	copyCred := cred
	return &copyCred, nil
}

func (s *Store) Save(id ProviderID, cred Credential) error {
	all, err := s.readFile()
	if err != nil {
		return err
	}
	all[id] = cred
	if err := s.writeFile(all); err != nil {
		return err
	}
	return nil
}

func (s *Store) Delete(id ProviderID) error {
	all, err := s.readFile()
	if err != nil {
		return err
	}
	delete(all, id)
	if err := s.writeFile(all); err != nil {
		return err
	}
	return nil
}

func (s *Store) ListAll() (map[ProviderID]Credential, error) {
	all, err := s.readFile()
	if err != nil {
		return nil, err
	}
	out := make(map[ProviderID]Credential, len(all))
	for k, v := range all {
		out[k] = v
	}
	return out, nil
}

func (s *Store) readFile() (map[ProviderID]Credential, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[ProviderID]Credential{}, nil
		}
		return nil, fmt.Errorf("auth store: failed to read credential file: %w", err)
	}

	if len(content) == 0 {
		return map[ProviderID]Credential{}, nil
	}

	all := map[ProviderID]Credential{}
	if err := json.Unmarshal(content, &all); err != nil {
		return nil, fmt.Errorf("auth store: failed to parse credential file: %w", err)
	}
	return all, nil
}

func (s *Store) writeFile(all map[ProviderID]Credential) error {
	content, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("auth store: failed to encode credentials: %w", err)
	}
	content = append(content, '\n')

	file, err := os.OpenFile(s.path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("auth store: failed to open credential file for writing: %w", err)
	}
	defer file.Close()

	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("auth store: failed to set credential file permissions: %w", err)
	}

	if _, err := file.Write(content); err != nil {
		return fmt.Errorf("auth store: failed to write credential file: %w", err)
	}

	return nil
}
