package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"

	"apk-source-sink/internal/contracts"
)

const MaxAPKBytes int64 = 1 << 30

// ArtifactIdentity freezes the submitted APK bytes before any archive
// inspection. It deliberately contains no package, ZIP, DEX, or execution
// behavior.
type ArtifactIdentity struct {
	SHA256    string
	SizeBytes int64
}

// IdentifyArtifact opens one local regular file read-only and computes its
// identity in a bounded streaming pass.
func IdentifyArtifact(root, reference string) (ArtifactIdentity, error) {
	path, err := contracts.ResolveRegularFile(root, reference)
	if err != nil {
		return ArtifactIdentity{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return ArtifactIdentity{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return ArtifactIdentity{}, err
	}
	if !info.Mode().IsRegular() {
		return ArtifactIdentity{}, errors.New("APK input is not a regular file")
	}
	if info.Size() < 1 || info.Size() > MaxAPKBytes {
		return ArtifactIdentity{}, errors.New("APK input size is outside the accepted bound")
	}

	hasher := sha256.New()
	size, err := io.Copy(hasher, io.LimitReader(file, MaxAPKBytes+1))
	if err != nil {
		return ArtifactIdentity{}, err
	}
	if size != info.Size() || size > MaxAPKBytes {
		return ArtifactIdentity{}, errors.New("APK changed or exceeded its bound during identity")
	}
	return ArtifactIdentity{
		SHA256:    "sha256:" + hex.EncodeToString(hasher.Sum(nil)),
		SizeBytes: size,
	}, nil
}
