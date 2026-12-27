// Package admin serves a local, read-only operations view.
package admin

import _ "embed"

//go:embed index.html
var Page []byte
