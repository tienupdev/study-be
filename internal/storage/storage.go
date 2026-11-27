// Package storage provides a simple image-upload utility that saves files under
// a public directory organised by subfolder. There is no cloud bucket yet, so
// images are written to disk under PUBLIC_DIR/{subfolder} and served back over
// HTTP from the /public/ prefix.
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Storage saves uploaded images to disk under PublicDir and constructs the
// public URL paths used to retrieve them.
type Storage struct {
	// PublicDir is the on-disk root for uploads (e.g. "public").
	PublicDir string
}

// UploadImage writes the contents of src into PublicDir/subfolder using a
// unique filename derived from originalName. It returns the public URL path
// (e.g. "/public/patients/20060102T150405_ab12cd34.jpg") that can be used to
// retrieve the image. The subfolder name depends on the image type, for
// example "patients" or "prescriptions".
func (s *Storage) UploadImage(src io.Reader, subfolder, originalName string) (string, error) {
	dir := filepath.Join(s.PublicDir, subfolder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create upload dir: %w", err)
	}

	ext := sanitizeExt(filepath.Ext(originalName))
	name := uniqueName(ext)
	dst := filepath.Join(dir, name)

	out, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, src); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return s.urlPath(subfolder, name), nil
}

// DeleteImage removes the file referenced by the given URL path. Missing files
// are ignored so deleting an already-removed image is not an error.
func (s *Storage) DeleteImage(urlPath string) error {
	rel := strings.TrimPrefix(urlPath, "/"+s.PublicDir+"/")
	full := filepath.Join(s.PublicDir, rel)
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *Storage) urlPath(subfolder, name string) string {
	rel := filepath.ToSlash(filepath.Join(s.PublicDir, subfolder, name))
	return "/" + strings.TrimPrefix(rel, "/")
}

// sanitizeExt returns a lowercased, allow-listed image extension, defaulting to
// ".jpg" for anything unexpected.
func sanitizeExt(ext string) string {
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return ext
	default:
		return ".jpg"
	}
}

// uniqueName builds a timestamped, randomised filename to avoid collisions.
func uniqueName(ext string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s%s", time.Now().UTC().Format("20060102T150405"), hex.EncodeToString(b), ext)
}
