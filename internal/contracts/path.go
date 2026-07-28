package contracts

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
)

// ResolveRegularFile resolves one normalized relative POSIX reference beneath
// a real root and rejects every symlink and non-regular final object.
func ResolveRegularFile(root, reference string) (string, error) {
	if err := ValidateArchiveReference(reference); err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 || !rootInfo.IsDir() {
		return "", errors.New("path root is not a real directory")
	}
	rootHandle, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer rootHandle.Close()

	segments := strings.Split(reference, "/")
	for index := range segments {
		current := strings.Join(segments[:index+1], "/")
		info, err := rootHandle.Lstat(current)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("symbolic links are forbidden")
		}
		if index < len(segments)-1 && !info.IsDir() {
			return "", errors.New("path component is not a directory")
		}
		if index == len(segments)-1 && !info.Mode().IsRegular() {
			return "", errors.New("referenced object is not a regular file")
		}
	}

	file, err := rootHandle.OpenFile(reference, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("opened object is not a regular file")
	}
	return filepath.Join(root, filepath.FromSlash(reference)), nil
}

// ValidateArchiveReference accepts only normalized, non-empty relative POSIX
// paths with no traversal, empty segments, backslashes, or NUL bytes.
func ValidateArchiveReference(reference string) error {
	if reference == "" || len(reference) > 1024 || !utf8.ValidString(reference) {
		return errors.New("archive reference is empty, oversized, or invalid UTF-8")
	}
	if path.IsAbs(reference) || strings.Contains(reference, `\`) ||
		strings.ContainsRune(reference, 0) || path.Clean(reference) != reference ||
		reference == "." {
		return errors.New("archive reference is not normalized relative POSIX")
	}
	for _, segment := range strings.Split(reference, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("archive reference contains an unsafe segment")
		}
	}
	return nil
}
