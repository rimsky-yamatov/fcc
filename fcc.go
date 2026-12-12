// Package fcc embeds the C library sources shipped with the compiler.
package fcc

import "embed"

// Assets holds the library headers (lib/) and their implementations (include/).
//
//go:embed all:lib all:include
var Assets embed.FS
