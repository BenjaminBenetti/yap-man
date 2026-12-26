// Package extension holds the GNOME Shell extension, so that the yap-man binary
// can install it.
package extension

import "embed"

// UUID is the extension's name to GNOME. It is also in src/metadata.json.
const UUID = "yap-man@benjaminbenetti.github.com"

// Files are the extension's files, under src.
//
//go:embed src
var Files embed.FS
