// Package admin serves a local operations console.
package admin

import _ "embed"

//go:embed index.html
var Page []byte

//go:embed console.js
var Script []byte
