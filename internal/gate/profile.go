package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"

	"apk-source-sink/internal/contracts"
)

// ProfilePaths names every local immutable input required by the scan profile.
type ProfilePaths struct {
	Profile    string
	Capability string
	Rule       string
	Policy     string
	Engine     string
	Image      string
	Platform   string
	Summary    string
	Template   string
	Isolation  string
	Seccomp    string
}

// PinnedProfile is the validated local profile identity set.
type PinnedProfile struct {
	ProfileID string
	Digests   map[string]string
}

type pinnedAsset struct {
	name         string
	profileField string
	path         string
}

// LoadPinnedProfile loads only explicitly named regular files beneath root,
// validates DC-006/DC-007, and binds every asset byte-for-byte to the profile.
func LoadPinnedProfile(root string, paths ProfilePaths) (PinnedProfile, error) {
	if err := validateDistinctPaths(paths); err != nil {
		return PinnedProfile{}, err
	}
	profileRaw, err := readLocal(root, paths.Profile)
	if err != nil {
		return PinnedProfile{}, fmt.Errorf("profile: %w", err)
	}
	if err := contracts.ValidateContract("DC-006", profileRaw); err != nil {
		return PinnedProfile{}, err
	}
	profileValue, err := contracts.ParseStrictJSON(profileRaw)
	if err != nil {
		return PinnedProfile{}, err
	}
	profileObject := profileValue.(map[string]any)

	capabilityRaw, err := readLocal(root, paths.Capability)
	if err != nil {
		return PinnedProfile{}, fmt.Errorf("capability manifest: %w", err)
	}
	if err := contracts.ValidateContract("DC-007", capabilityRaw); err != nil {
		return PinnedProfile{}, err
	}
	capabilityValue, err := contracts.ParseStrictJSON(capabilityRaw)
	if err != nil {
		return PinnedProfile{}, err
	}
	capabilityObject := capabilityValue.(map[string]any)

	assets := []pinnedAsset{
		{"rule", "rule_sha256", paths.Rule},
		{"policy", "policy_sha256", paths.Policy},
		{"engine", "engine_sha256", paths.Engine},
		{"image", "image_sha256", paths.Image},
		{"platform", "platform_sha256", paths.Platform},
		{"summary", "summary_sha256", paths.Summary},
		{"template", "template_sha256", paths.Template},
		{"isolation", "isolation_sha256", paths.Isolation},
		{"seccomp", "seccomp_sha256", paths.Seccomp},
	}
	digests := make(map[string]string, len(assets)+2)
	for _, asset := range assets {
		content, err := readLocal(root, asset.path)
		if err != nil {
			return PinnedProfile{}, fmt.Errorf("%s identity: %w", asset.name, err)
		}
		actual := digest(content)
		expected, ok := profileObject[asset.profileField].(string)
		if !ok || actual != expected {
			return PinnedProfile{}, fmt.Errorf(
				"%s identity mismatch: got %s, want %s",
				asset.name,
				actual,
				expected,
			)
		}
		if asset.name == "image" && !immutableImageReference(content) {
			return PinnedProfile{}, errors.New("image identity is a mutable or malformed reference")
		}
		digests[asset.name] = actual
	}

	producer, ok := capabilityObject["producer"].(map[string]any)
	if !ok || producer["sha256"] != digests["engine"] {
		return PinnedProfile{}, errors.New("capability producer does not match pinned engine")
	}
	digests["capability"] = digest(capabilityRaw)
	digests["profile"] = digest(profileRaw)
	profileID, _ := profileObject["profile_id"].(string)
	return PinnedProfile{ProfileID: profileID, Digests: digests}, nil
}

func validateDistinctPaths(paths ProfilePaths) error {
	values := []struct {
		name string
		path string
	}{
		{"profile", paths.Profile},
		{"capability", paths.Capability},
		{"rule", paths.Rule},
		{"policy", paths.Policy},
		{"engine", paths.Engine},
		{"image", paths.Image},
		{"platform", paths.Platform},
		{"summary", paths.Summary},
		{"template", paths.Template},
		{"isolation", paths.Isolation},
		{"seccomp", paths.Seccomp},
	}
	seen := make(map[string]string, len(values))
	for _, value := range values {
		if value.path == "" {
			return fmt.Errorf("%s identity path is required", value.name)
		}
		if prior, exists := seen[value.path]; exists {
			return fmt.Errorf("%s and %s share one identity path", prior, value.name)
		}
		seen[value.path] = value.name
	}
	return nil
}

func readLocal(root, reference string) ([]byte, error) {
	path, err := contracts.ResolveRegularFile(root, reference)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(content) > contracts.MaxContractBytes {
		return nil, contracts.ErrContractTooLarge
	}
	return content, nil
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func immutableImageReference(content []byte) bool {
	reference := strings.TrimSpace(string(content))
	if reference == "" || strings.ContainsAny(reference, " \t\r\n") {
		return false
	}
	separator := strings.LastIndex(reference, "@sha256:")
	if separator <= 0 || separator+len("@sha256:")+64 != len(reference) {
		return false
	}
	for _, character := range reference[separator+len("@sha256:"):] {
		if (character < '0' || character > '9') &&
			(character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}
