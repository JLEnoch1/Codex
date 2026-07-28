package contracts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSEC006UnsafeFilesystemPaths(t *testing.T) {
	root := t.TempDir()
	safe := filepath.Join(root, "safe.json")
	if err := os.WriteFile(safe, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveRegularFile(root, "safe.json"); err != nil {
		expectedSEC006Failure(t, "safe relative regular file was rejected")
	}

	outsideRoot := t.TempDir()
	outsideFile := filepath.Join(outsideRoot, "outside.json")
	if err := os.WriteFile(outsideFile, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlink := filepath.Join(root, "outside-link.json")
	if err := os.Symlink(outsideFile, symlink); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name      string
		reference string
	}{
		{"absolute", outsideFile},
		{"traversal", "../" + filepath.Base(outsideRoot) + "/outside.json"},
		{"symlink", "outside-link.json"},
		{"non-regular directory", "."},
		{"cross-root", filepath.Join("..", filepath.Base(outsideRoot), "outside.json")},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if _, err := ResolveRegularFile(root, item.reference); err == nil {
				expectedSEC006Failure(t, item.name+" path was accepted")
			}
		})
	}
}

func TestSEC006UnsafeArchiveReferences(t *testing.T) {
	unsafe := []string{
		"/absolute/report.json",
		"../escape.json",
		"nested/../../escape.json",
		`windows\separator.json`,
		"empty//segment.json",
		".",
		"nested/./entry.json",
		string([]byte{'n', 'u', 'l', 0, 'x'}),
	}
	for _, reference := range unsafe {
		t.Run(reference, func(t *testing.T) {
			if err := ValidateArchiveReference(reference); err == nil {
				expectedSEC006Failure(t, "unsafe archive reference was accepted")
			}
		})
	}
}

func expectedSEC006Failure(t *testing.T, message string) {
	t.Helper()
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:SEC-006: %s", message)
}
