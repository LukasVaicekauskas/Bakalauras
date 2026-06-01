package media

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
)

// Store writes uploaded files under Root (absolute path).
type Store struct {
	Root string
}

var safeNameRe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// SanitizeOriginalFilename keeps basename and strips risky characters.
func SanitizeOriginalFilename(name string) string {
	base := filepath.Base(name)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		return "file"
	}
	base = safeNameRe.ReplaceAllString(base, "_")
	if len(base) > 120 {
		base = base[:120]
	}
	return base
}

// FilePath returns an absolute path for a stored relative path, or error if unsafe.
func (s *Store) FilePath(storedRelative string) (string, error) {
	if storedRelative == "" || strings.Contains(storedRelative, "..") {
		return "", fmt.Errorf("%s", usermsg.InvalidStoredPath)
	}
	clean := filepath.Clean(storedRelative)
	if filepath.IsAbs(clean) {
		return "", fmt.Errorf("%s", usermsg.InvalidStoredPath)
	}
	abs := filepath.Join(s.Root, clean)
	// Ensure result is still under Root
	rootAbs, err := filepath.Abs(s.Root)
	if err != nil {
		return "", err
	}
	outAbs, err := filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(outAbs, rootAbs+string(os.PathSeparator)) && outAbs != rootAbs {
		return "", fmt.Errorf("%s", usermsg.PathEscapesMediaRoot)
	}
	return outAbs, nil
}

// Save stores reader content under personID folder; returns relative path and bytes written.
func (s *Store) Save(personID string, originalFilename string, r io.Reader) (relPath string, written int64, err error) {
	if err := os.MkdirAll(filepath.Join(s.Root, personID), 0o755); err != nil {
		return "", 0, err
	}
	safe := SanitizeOriginalFilename(originalFilename)
	id := uuid.New().String()
	fname := fmt.Sprintf("%s_%s", id, safe)
	relPath = filepath.Join(personID, fname)
	abs, err := s.FilePath(relPath)
	if err != nil {
		return "", 0, err
	}
	f, err := os.Create(abs)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	written, err = io.Copy(f, r)
	if err != nil {
		_ = os.Remove(abs)
		return "", 0, err
	}
	return filepath.ToSlash(relPath), written, nil
}

// Remove deletes a file by stored relative path.
func (s *Store) Remove(storedRelative string) error {
	abs, err := s.FilePath(storedRelative)
	if err != nil {
		return err
	}
	return os.Remove(abs)
}

// AllowedMime reports whether we accept this MIME for upload.
func AllowedMime(mime string) bool {
	mime = strings.TrimSpace(strings.ToLower(mime))
	if strings.HasPrefix(mime, "image/") {
		switch {
		case strings.HasPrefix(mime, "image/jpeg"), strings.HasPrefix(mime, "image/png"),
			strings.HasPrefix(mime, "image/gif"), strings.HasPrefix(mime, "image/webp"):
			return true
		default:
			return false
		}
	}
	switch mime {
	case "application/pdf",
		"text/plain",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return true
	default:
		return false
	}
}

// GuessExtFromMime returns a file extension including dot, or empty.
func GuessExtFromMime(mime string) string {
	switch strings.ToLower(mime) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "application/msword":
		return ".doc"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	default:
		return ""
	}
}

// IsImageMime returns true for image/* we allow.
func IsImageMime(mime string) bool {
	m := strings.ToLower(strings.TrimSpace(mime))
	return strings.HasPrefix(m, "image/jpeg") || strings.HasPrefix(m, "image/png") ||
		strings.HasPrefix(m, "image/gif") || strings.HasPrefix(m, "image/webp")
}
