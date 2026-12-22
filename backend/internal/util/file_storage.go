package util

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const DefaultMaxUploadBytes int64 = 10 * 1024 * 1024 // 10 MB

var allowedExtensions = map[string]bool{
	".pdf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".txt":  true,
	".md":   true,
	".csv":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".zip":  true,
}

// LocalFileStorage securely stores and resolves uploaded files on the local filesystem.
type LocalFileStorage struct {
	baseDir  string
	maxBytes int64
}

// NewLocalFileStorage creates a LocalFileStorage rooted at baseDir.
func NewLocalFileStorage(baseDir string, maxBytes int64) (*LocalFileStorage, error) {
	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve upload directory: %w", err)
	}
	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxUploadBytes
	}
	return &LocalFileStorage{
		baseDir:  absDir,
		maxBytes: maxBytes,
	}, nil
}

// Save validates file size and extension, generates a safe UUID filename, and writes the file.
func (s *LocalFileStorage) Save(header *multipart.FileHeader) (originalName, storedName, contentType string, size int64, err error) {
	if header == nil {
		return "", "", "", 0, NewBadRequestError("FILE_REQUIRED", "A file must be provided")
	}
	if header.Size <= 0 {
		return "", "", "", 0, NewBadRequestError("EMPTY_FILE", "Uploaded file cannot be empty")
	}
	if header.Size > s.maxBytes {
		return "", "", "", 0, NewBadRequestError("FILE_TOO_LARGE", fmt.Sprintf("File exceeds maximum allowed size of %d MB", s.maxBytes/(1024*1024)))
	}

	cleanOriginal := filepath.Base(strings.TrimSpace(header.Filename))
	ext := strings.ToLower(filepath.Ext(cleanOriginal))
	if !allowedExtensions[ext] {
		return "", "", "", 0, NewBadRequestError("UNSUPPORTED_FILE_TYPE", "File type is not permitted")
	}

	src, err := header.Open()
	if err != nil {
		return "", "", "", 0, NewInternalError(err)
	}
	defer func() { _ = src.Close() }()

	// Detect content type from leading bytes
	sniff := make([]byte, 512)
	n, _ := src.Read(sniff)
	detectedType := http.DetectContentType(sniff[:n])
	if _, seekErr := src.Seek(0, io.SeekStart); seekErr != nil {
		return "", "", "", 0, NewInternalError(seekErr)
	}

	storedName = uuid.NewString() + ext
	destPath, err := s.ResolvePath(storedName)
	if err != nil {
		return "", "", "", 0, err
	}

	dst, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o640)
	if err != nil {
		return "", "", "", 0, NewInternalError(err)
	}
	defer func() { _ = dst.Close() }()

	written, err := io.Copy(dst, io.LimitReader(src, s.maxBytes+1))
	if err != nil {
		_ = os.Remove(destPath)
		return "", "", "", 0, NewInternalError(err)
	}
	if written > s.maxBytes {
		_ = os.Remove(destPath)
		return "", "", "", 0, NewBadRequestError("FILE_TOO_LARGE", "File exceeds maximum allowed size")
	}

	if ct := header.Header.Get("Content-Type"); ct != "" && ct != "application/octet-stream" {
		detectedType = ct
	}

	return cleanOriginal, storedName, detectedType, written, nil
}

// ResolvePath verifies storedFilename contains no path traversal and resolves inside baseDir.
func (s *LocalFileStorage) ResolvePath(storedFilename string) (string, error) {
	if storedFilename == "" ||
		strings.Contains(storedFilename, "..") ||
		strings.ContainsAny(storedFilename, `/\`) {
		return "", NewBadRequestError("INVALID_FILENAME", "Invalid stored filename")
	}

	candidate := filepath.Join(s.baseDir, storedFilename)
	absCandidate, err := filepath.Abs(candidate)
	if err != nil {
		return "", NewInternalError(err)
	}

	rel, err := filepath.Rel(s.baseDir, absCandidate)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", NewForbiddenError("PATH_TRAVERSAL_DENIED", "Invalid file path")
	}

	return absCandidate, nil
}

// Delete removes a previously stored file if it exists. Missing files are ignored.
func (s *LocalFileStorage) Delete(storedFilename string) error {
	path, err := s.ResolvePath(storedFilename)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove stored file %q: %w", storedFilename, err)
	}
	return nil
}
