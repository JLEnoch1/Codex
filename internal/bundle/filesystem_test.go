package bundle

import (
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestUT009OutputClaimFormsAndExclusion(t *testing.T) {
	t.Run("absent path creation", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "new-output")
		claim, err := ClaimOutput(root, "scan-absent")
		if err != nil {
			expectedFilesystemFailure(t, "absent output path was rejected")
		}
		assertPrivateDirectory(t, root)
		assertPrivateDirectory(t, claim.StageDir)
	})

	t.Run("existing empty directory", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "empty-output")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := ClaimOutput(root, "scan-empty"); err != nil {
			expectedFilesystemFailure(t, "existing safely empty directory was rejected")
		}
	})

	t.Run("concurrent exclusive claim", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "contended-output")
		start := make(chan struct{})
		results := make(chan error, 2)
		var workers sync.WaitGroup
		workers.Add(2)
		for index := 0; index < 2; index++ {
			go func() {
				defer workers.Done()
				<-start
				_, err := ClaimOutput(root, "scan-contended")
				results <- err
			}()
		}
		close(start)
		workers.Wait()
		close(results)
		successes := 0
		for err := range results {
			if err == nil {
				successes++
			}
		}
		if successes != 1 {
			expectedFilesystemFailure(t, "two owners did not resolve to exactly one successful claim")
		}
	})

	t.Run("non-empty rejection preserves bytes", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "non-empty")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		existing := filepath.Join(root, "owned.txt")
		if err := os.WriteFile(existing, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ClaimOutput(root, "scan-non-empty"); err == nil {
			expectedFilesystemFailure(t, "non-empty output directory was accepted")
		}
		assertFileContent(t, existing, "original")
	})

	t.Run("symlink rejection", func(t *testing.T) {
		parent := t.TempDir()
		target := filepath.Join(parent, "real")
		if err := os.Mkdir(target, 0o700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(parent, "linked-output")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if _, err := ClaimOutput(link, "scan-link"); err == nil {
			expectedFilesystemFailure(t, "symlinked output root was accepted")
		}
	})
}

func TestUT010NoReplaceManifestLastAndRecovery(t *testing.T) {
	t.Run("private staged files", func(t *testing.T) {
		claim := mustClaim(t, "private")
		if err := claim.StageFile("reports/report.json", []byte("{}")); err != nil {
			expectedFilesystemFailure(t, "safe staged file was rejected")
		}
		info, err := os.Stat(filepath.Join(claim.StageDir, "reports", "report.json"))
		if err != nil || info.Mode().Perm() != 0o600 || !info.Mode().IsRegular() {
			expectedFilesystemFailure(t, "staged output is not a mode 0600 regular file")
		}
	})

	t.Run("per-file no-replace", func(t *testing.T) {
		claim := mustClaim(t, "no-replace")
		target := filepath.Join(claim.Root, "report.json")
		if err := os.WriteFile(target, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := claim.StageFile("report.json", []byte("replacement")); err != nil {
			t.Fatal(err)
		}
		if err := claim.Promote("report.json"); err == nil {
			expectedFilesystemFailure(t, "promotion overwrote a pre-existing file")
		}
		assertFileContent(t, target, "original")
	})

	t.Run("manifest last sync order", func(t *testing.T) {
		claim := mustClaim(t, "manifest-last")
		if err := claim.StageFile("report.json", []byte("{}")); err != nil {
			t.Fatal(err)
		}
		if err := claim.Promote("report.json"); err != nil {
			expectedFilesystemFailure(t, "safe file promotion failed")
		}
		if err := claim.CommitManifest([]byte(`{"schema_version":"bundle-manifest/v1"}`)); err != nil {
			expectedFilesystemFailure(t, "manifest commit failed")
		}
		want := []string{
			"SYNC_FILE:report.json",
			"PROMOTE:report.json",
			"SYNC_DIR:.",
			"WRITE_MANIFEST",
			"SYNC_FILE:bundle-manifest.json",
			"SYNC_DIR:.",
		}
		if !reflect.DeepEqual(claim.Events(), want) {
			expectedFilesystemFailure(t, "manifest was not written and synced after every content file")
		}
	})

	t.Run("interrupted stale staging is inspected not resumed", func(t *testing.T) {
		claim := mustClaim(t, "stale")
		if err := claim.StageFile("partial.json", []byte("partial")); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-2 * time.Hour)
		if err := os.Chtimes(claim.StageDir, old, old); err != nil {
			t.Fatal(err)
		}
		entries, err := InspectStaging(claim.Root, time.Now().Add(-time.Hour))
		if err != nil || len(entries) != 1 || !entries[0].Stale {
			expectedFilesystemFailure(t, "stale interrupted staging was not disclosed")
		}
		if _, err := os.Stat(claim.StageDir); err != nil {
			expectedFilesystemFailure(t, "stale staging was automatically deleted or repaired")
		}
		if _, err := ClaimOutput(claim.Root, "scan-resume"); err == nil {
			expectedFilesystemFailure(t, "interrupted output root was merged or resumed in place")
		}
	})
}

func mustClaim(t *testing.T, name string) *Claim {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	claim, err := ClaimOutput(root, "scan-"+name)
	if err != nil {
		expectedFilesystemFailure(t, "test output claim failed")
	}
	return claim
}

func assertPrivateDirectory(t *testing.T, path string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 ||
		info.Mode().Perm() != 0o700 {
		expectedFilesystemFailure(t, "claimed or staging directory is not a real mode 0700 directory")
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		expectedFilesystemFailure(t, "pre-existing file bytes changed")
	}
}

func expectedFilesystemFailure(t *testing.T, message string) {
	t.Helper()
	selector := os.Getenv("TEST_SELECTOR")
	if selector == "" {
		selector = "UT-009,UT-010"
	}
	t.Fatalf("EXPECTED_ASSERTION_FAILURE:%s: %s", selector, message)
}
