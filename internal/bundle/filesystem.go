package bundle

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"apk-source-sink/internal/contracts"
)

const (
	claimLockName = ".apk-source-sink.claim"
	stagePrefix   = ".staging-"
	manifestName  = "bundle-manifest.json"
)

// Claim is an exclusive local publication handle.
type Claim struct {
	Root     string
	StageDir string
	lockPath string
	mu       sync.Mutex
	events   []string
}

// StageInspection describes an interrupted staging directory without changing
// or repairing it.
type StageInspection struct {
	Path  string
	Stale bool
}

// ClaimOutput exclusively claims an absent output or an existing empty real
// directory, then creates private scan staging beneath the claimed root.
func ClaimOutput(root, scanID string) (*Claim, error) {
	if root == "" || filepath.Clean(root) != root {
		return nil, errors.New("output root is not normalized")
	}
	if err := validateStageID(scanID); err != nil {
		return nil, err
	}

	createdRoot := false
	info, err := os.Lstat(root)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.Mkdir(root, 0o700); err != nil {
			return nil, err
		}
		createdRoot = true
	case err != nil:
		return nil, err
	case info.Mode()&os.ModeSymlink != 0 || !info.IsDir():
		return nil, errors.New("output root is not a real directory")
	default:
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil, err
		}
		if len(entries) != 0 {
			return nil, errors.New("output root is not empty")
		}
	}

	lockPath := filepath.Join(root, claimLockName)
	lock, err := os.OpenFile(
		lockPath,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW,
		0o600,
	)
	if err != nil {
		if createdRoot {
			_ = os.Remove(root)
		}
		return nil, fmt.Errorf("claim output: %w", err)
	}
	if _, err := lock.WriteString(scanID + "\n"); err != nil {
		_ = lock.Close()
		return nil, err
	}
	if err := lock.Sync(); err != nil {
		_ = lock.Close()
		return nil, err
	}
	if err := lock.Close(); err != nil {
		return nil, err
	}

	stage := filepath.Join(root, stagePrefix+scanID)
	if err := os.Mkdir(stage, 0o700); err != nil {
		return nil, err
	}
	if err := syncDirectory(root); err != nil {
		return nil, err
	}
	return &Claim{Root: root, StageDir: stage, lockPath: lockPath}, nil
}

// StageFile exclusively creates and syncs one private bounded regular file.
func (claim *Claim) StageFile(relative string, content []byte) error {
	claim.mu.Lock()
	defer claim.mu.Unlock()
	if relative == manifestName {
		return errors.New("bundle manifest is reserved for the commit operation")
	}
	if err := contracts.ValidateArchiveReference(relative); err != nil {
		return err
	}
	if len(content) > contracts.MaxContractBytes {
		return contracts.ErrContractTooLarge
	}
	parent := filepath.Dir(filepath.FromSlash(relative))
	if parent != "." {
		if err := mkdirPrivateTree(claim.StageDir, parent); err != nil {
			return err
		}
	}
	target := filepath.Join(claim.StageDir, filepath.FromSlash(relative))
	file, err := os.OpenFile(
		target,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW,
		0o600,
	)
	if err != nil {
		return err
	}
	writeErr := writeAndSync(file, content)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	claim.events = append(claim.events, "SYNC_FILE:"+relative)
	return nil
}

// Promote publishes one staged file using same-filesystem hard-link creation,
// whose existing-target failure provides atomic no-replace semantics.
func (claim *Claim) Promote(relative string) error {
	claim.mu.Lock()
	defer claim.mu.Unlock()
	if err := contracts.ValidateArchiveReference(relative); err != nil {
		return err
	}
	source := filepath.Join(claim.StageDir, filepath.FromSlash(relative))
	sourceInfo, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if sourceInfo.Mode()&os.ModeSymlink != 0 || !sourceInfo.Mode().IsRegular() {
		return errors.New("staged source is not a regular file")
	}
	parent := filepath.Dir(filepath.FromSlash(relative))
	if parent != "." {
		if err := mkdirPrivateTree(claim.Root, parent); err != nil {
			return err
		}
	}
	target := filepath.Join(claim.Root, filepath.FromSlash(relative))
	if err := os.Link(source, target); err != nil {
		return fmt.Errorf("no-replace promotion: %w", err)
	}
	if err := os.Remove(source); err != nil {
		return err
	}
	claim.events = append(claim.events, "PROMOTE:"+relative)
	if err := syncDirectory(filepath.Dir(target)); err != nil {
		return err
	}
	claim.events = append(claim.events, "SYNC_DIR:"+slashRelativeDir(parent))
	return nil
}

// CommitManifest removes only successful empty claim artifacts, then creates
// and syncs the manifest as the final logical commit marker.
func (claim *Claim) CommitManifest(content []byte) error {
	claim.mu.Lock()
	defer claim.mu.Unlock()
	if len(content) > contracts.MaxContractBytes {
		return contracts.ErrContractTooLarge
	}
	target := filepath.Join(claim.Root, manifestName)
	if _, err := os.Lstat(target); err == nil {
		return errors.New("bundle manifest already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := ensureStageContainsNoFiles(claim.StageDir); err != nil {
		return err
	}
	if err := os.RemoveAll(claim.StageDir); err != nil {
		return err
	}
	if err := os.Remove(claim.lockPath); err != nil {
		return err
	}

	file, err := os.OpenFile(
		target,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW,
		0o600,
	)
	if err != nil {
		return err
	}
	claim.events = append(claim.events, "WRITE_MANIFEST")
	writeErr := writeAndSync(file, content)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	claim.events = append(claim.events, "SYNC_FILE:"+manifestName)
	if err := syncDirectory(claim.Root); err != nil {
		return err
	}
	claim.events = append(claim.events, "SYNC_DIR:.")
	return nil
}

// Events returns a copy of the observable publication durability order.
func (claim *Claim) Events() []string {
	claim.mu.Lock()
	defer claim.mu.Unlock()
	return append([]string(nil), claim.events...)
}

// InspectStaging reports staging directories and staleness without mutation.
func InspectStaging(root string, staleBefore time.Time) ([]StageInspection, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("inspection root is not a real directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var inspections []StageInspection
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), stagePrefix) {
			continue
		}
		path := filepath.Join(root, entry.Name())
		stageInfo, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if stageInfo.Mode()&os.ModeSymlink != 0 || !stageInfo.IsDir() {
			return nil, errors.New("staging entry is not a real directory")
		}
		inspections = append(inspections, StageInspection{
			Path:  path,
			Stale: stageInfo.ModTime().Before(staleBefore),
		})
	}
	return inspections, nil
}

func validateStageID(scanID string) error {
	if scanID == "" || len(scanID) > 128 {
		return errors.New("scan staging ID is invalid")
	}
	for _, character := range scanID {
		if !unicode.IsLetter(character) && !unicode.IsDigit(character) &&
			character != '-' && character != '_' {
			return errors.New("scan staging ID contains an unsafe character")
		}
	}
	return nil
}

func mkdirPrivateTree(root, relative string) error {
	if err := contracts.ValidateArchiveReference(filepath.ToSlash(relative)); err != nil {
		return err
	}
	current := root
	for _, segment := range strings.Split(filepath.ToSlash(relative), "/") {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if err := os.Mkdir(current, 0o700); err != nil {
				return err
			}
		case err != nil:
			return err
		case info.Mode()&os.ModeSymlink != 0 || !info.IsDir():
			return errors.New("publication parent is not a real directory")
		}
	}
	return nil
}

func writeAndSync(file *os.File, content []byte) error {
	written := 0
	for written < len(content) {
		count, err := file.Write(content[written:])
		if err != nil {
			return err
		}
		written += count
	}
	return file.Sync()
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func ensureStageContainsNoFiles(stage string) error {
	return filepath.WalkDir(stage, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != stage && !entry.IsDir() {
			return errors.New("unpromoted staged files prevent manifest commit")
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return errors.New("symbolic links are forbidden in staging")
		}
		return nil
	})
}

func slashRelativeDir(relative string) string {
	if relative == "." {
		return "."
	}
	return filepath.ToSlash(relative)
}
