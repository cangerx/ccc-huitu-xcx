package migrations

import "embed"

// FS contains versioned database migrations shipped with the binary.
// Migration filenames must follow: NNNNNN_name.up.sql / NNNNNN_name.down.sql.
//
//go:embed *.sql
var FS embed.FS
