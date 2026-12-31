package migrations

import _ "embed"

//go:embed 001.sql
var Initial string

//go:embed 002.sql
var Posting string

//go:embed 003.sql
var Quarantine string

//go:embed 004.sql
var DayChecks string

//go:embed 005.sql
var WalletControls string

//go:embed 006.sql
var Identity string

//go:embed 007.sql
var Clearing string

//go:embed 008.sql
var Risk string

//go:embed 009.sql
var Reconciliation string

//go:embed 010.sql
var Operations string

//go:embed 011.sql
var Customer string
