// Package profiles manages additional desktop accounts. The primary account
// keeps using the application's original config and cache directories.
package profiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const nameFile = "profile-name.txt"

type Profile struct {
	ID   string
	Name string
}

// Store uses the same layout and profile IDs as previous versions.
type Store string

func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	b, err := hex.DecodeString(id)
	return err == nil && hex.EncodeToString(b) == id
}

func validName(name string) bool {
	count := utf8.RuneCountInString(name)
	return utf8.ValidString(name) && count > 0 && count <= 48 && strings.TrimSpace(name) != "" &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

func readName(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("invalid account name file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 193))
	if err != nil {
		return "", err
	}
	if !validName(string(data)) {
		return "", errors.New("invalid account name")
	}
	return string(data), nil
}

func (s Store) Load(id string) (Profile, error) {
	if !validID(id) {
		return Profile{}, errors.New("invalid account identifier")
	}
	root := string(s)
	for _, dir := range []string{root, filepath.Join(root, id)} {
		info, err := os.Lstat(dir)
		if err != nil {
			return Profile{}, err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return Profile{}, errors.New("invalid account directory")
		}
	}
	name, err := readName(filepath.Join(root, id, nameFile))
	if err != nil {
		return Profile{}, err
	}
	return Profile{ID: id, Name: name}, nil
}

func (s Store) List() ([]Profile, error) {
	entries, err := os.ReadDir(string(s))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	list := make([]Profile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			if profile, err := s.Load(entry.Name()); err == nil {
				list = append(list, profile)
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, nil
}

func (s Store) Create(name string) (Profile, error) {
	name = strings.TrimSpace(name)
	if !validName(name) {
		return Profile{}, errors.New("invalid account name")
	}
	root := string(s)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return Profile{}, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return Profile{}, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return Profile{}, errors.New("invalid accounts directory")
	}
	var idBytes [16]byte
	rand.Read(idBytes[:])
	id := hex.EncodeToString(idBytes[:])
	folder := filepath.Join(root, id)
	if err := os.Mkdir(folder, 0o700); err != nil {
		return Profile{}, err
	}
	tmp := filepath.Join(folder, nameFile+".tmp")
	err = os.WriteFile(tmp, []byte(name), 0o600)
	if err == nil {
		err = os.Rename(tmp, filepath.Join(folder, nameFile))
	}
	if err != nil {
		_ = os.Remove(tmp)
		_ = os.Remove(folder) // only the new, empty folder
		return Profile{}, err
	}
	return Profile{ID: id, Name: name}, nil
}
