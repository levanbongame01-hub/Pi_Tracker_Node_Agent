// Package securestore persists Agent-owned sensitive data encrypted at rest.
package securestore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	keySize       = 32
	fileMagic     = "PNAE"
	fileVersion   = byte(1)
	nonceSizeV1   = 12
	storagePrefix = "pi-node-agent:securestore:v1:"
)

// Store keeps its per-Agent wrapping key in a dedicated Docker volume and
// encrypted records in a separate Agent data volume. It does not defend
// against a host/Docker administrator who can read both volumes.
type Store struct {
	dataDir string
	key     []byte
	agentID string
}

// Open creates or opens a Store. dataDir and keyDir must be separate,
// non-overlapping directories backed by separate Docker volumes.
func Open(dataDir, keyDir, agentID string) (*Store, error) {
	if strings.TrimSpace(agentID) == "" || len(agentID) > 128 {
		return nil, errors.New("agent ID must contain 1 to 128 non-whitespace characters")
	}
	dataPath, err := prepareDirectory(dataDir)
	if err != nil {
		return nil, fmt.Errorf("prepare data directory: %w", err)
	}
	keyPath, err := prepareDirectory(keyDir)
	if err != nil {
		return nil, fmt.Errorf("prepare key directory: %w", err)
	}
	if pathsOverlap(dataPath, keyPath) {
		return nil, errors.New("data and key directories must be separate and non-overlapping")
	}

	key, err := loadOrCreateKey(dataPath, filepath.Join(keyPath, "wrapping.key"))
	if err != nil {
		return nil, fmt.Errorf("load storage wrapping key: %w", err)
	}
	return &Store{dataDir: dataPath, key: key, agentID: agentID}, nil
}

// Write encrypts and atomically replaces one named record.
func (s *Store) Write(name string, plaintext []byte) error {
	if err := validateName(name); err != nil {
		return err
	}
	sealed, err := s.seal(name, plaintext)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(s.dataDir, ".record-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary record: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := setPrivateFileMode(tmp, 0600); err != nil {
		tmp.Close()
		return fmt.Errorf("restrict temporary record permissions: %w", err)
	}
	if _, err := tmp.Write(sealed); err != nil {
		tmp.Close()
		return fmt.Errorf("write encrypted record: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync encrypted record: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close encrypted record: %w", err)
	}
	if err := os.Rename(tmpName, filepath.Join(s.dataDir, name+".enc")); err != nil {
		return fmt.Errorf("commit encrypted record: %w", err)
	}
	return syncDirectory(s.dataDir)
}

// Read authenticates and decrypts one named record.
func (s *Store) Read(name string) ([]byte, error) {
	if err := validateName(name); err != nil {
		return nil, err
	}
	path := filepath.Join(s.dataDir, name+".enc")
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("encrypted record is not a regular file")
	}
	if !hasPrivateFilePermissions(info) {
		return nil, errors.New("encrypted record permissions are too broad")
	}
	sealed, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read encrypted record: %w", err)
	}
	return s.open(name, sealed)
}

// Delete removes one encrypted record. It does not claim forensic erasure.
func (s *Store) Delete(name string) error {
	if err := validateName(name); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.dataDir, name+".enc")); err != nil {
		return err
	}
	return syncDirectory(s.dataDir)
}

func (s *Store) seal(name string, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	out := make([]byte, 0, len(fileMagic)+1+len(nonce)+len(plaintext)+aead.Overhead())
	out = append(out, fileMagic...)
	out = append(out, fileVersion)
	out = append(out, nonce...)
	out = aead.Seal(out, nonce, plaintext, s.aad(name))
	return out, nil
}

func (s *Store) open(name string, sealed []byte) ([]byte, error) {
	if len(sealed) < len(fileMagic)+1+nonceSizeV1+16 || string(sealed[:4]) != fileMagic {
		return nil, errors.New("encrypted record has an invalid header")
	}
	if sealed[4] != fileVersion {
		return nil, fmt.Errorf("unsupported encrypted record version %d", sealed[4])
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceStart := len(fileMagic) + 1
	nonceEnd := nonceStart + aead.NonceSize()
	if len(sealed) < nonceEnd+aead.Overhead() {
		return nil, errors.New("encrypted record is truncated")
	}
	plaintext, err := aead.Open(nil, sealed[nonceStart:nonceEnd], sealed[nonceEnd:], s.aad(name))
	if err != nil {
		return nil, errors.New("encrypted record authentication failed")
	}
	return plaintext, nil
}

func (s *Store) aad(name string) []byte {
	return []byte(storagePrefix + s.agentID + ":" + name)
}

func prepareDirectory(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("directory path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("storage path must be a real directory, not a symlink")
	}
	if err := setPrivateDirectoryMode(abs, 0700); err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

func loadOrCreateKey(dataDir, path string) ([]byte, error) {
	key, err := readKey(path)
	if err == nil {
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// Never replace a missing wrapping key when encrypted records (or an
	// interrupted encrypted-record write) already exist. A fresh random key
	// could not decrypt those records and would mutate an already broken install.
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, fmt.Errorf("inspect Agent data before creating wrapping key: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".enc") ||
			(strings.HasPrefix(name, ".record-") && strings.HasSuffix(name, ".tmp")) {
			return nil, errors.New("wrapping key is missing while encrypted Agent data exists; refusing to create a replacement key")
		}
	}

	key = make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return readKey(path)
	}
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		file.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	if _, err := file.Write(key); err != nil {
		return nil, err
	}
	if err := file.Sync(); err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	ok = true
	return key, nil
}

func readKey(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("wrapping key must be a regular file")
	}
	if !hasPrivateFilePermissions(info) {
		return nil, errors.New("wrapping key permissions are too broad")
	}
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(key) != keySize {
		return nil, errors.New("wrapping key has an invalid length")
	}
	return key, nil
}

func validateName(name string) error {
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name ||
		strings.ContainsAny(name, "/\\") || strings.TrimSpace(name) != name {
		return errors.New("record name must be a simple file name")
	}
	return nil
}

func pathsOverlap(a, b string) bool {
	relAB, errAB := filepath.Rel(a, b)
	relBA, errBA := filepath.Rel(b, a)
	inside := func(rel string, err error) bool {
		return err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))))
	}
	return inside(relAB, errAB) || inside(relBA, errBA)
}
