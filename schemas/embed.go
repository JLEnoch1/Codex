// Package schemas exposes only the accepted, checked-in contract schemas.
package schemas

import "embed"

// Files contains no network or host-dependent resources.
//
//go:embed v1/*.schema.json
var Files embed.FS
