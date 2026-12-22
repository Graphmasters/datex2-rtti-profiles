//go:build tools

// Package tools keeps module versions that no package of this module
// imports, but that the module graph must select at a fixed version.
//
// golang.org/x/text v0.41.0 (needed for GO-2026-5970 and GO-2026-6629)
// requires golang.org/x/mod v0.38.0, which has GO-2026-6179 and
// GO-2026-6180 fixed only in v0.40.0. Importing the package here makes
// `go mod tidy` keep golang.org/x/mod at v0.40.0. The file is excluded
// from every build because of the build constraint above.
package tools

import (
	_ "golang.org/x/mod/semver"
)
