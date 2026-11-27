// Package migrations embeds the SQL migration files so they can be applied by
// the application at startup without depending on files on disk.
package migrations

import "embed"

// UpMigrations holds all "*.up.sql" migration files in alphabetical order.
//
//go:embed *.up.sql
var UpMigrations embed.FS

// DownMigrations holds all "*.down.sql" migration files in alphabetical order.
//
//go:embed *.down.sql
var DownMigrations embed.FS
