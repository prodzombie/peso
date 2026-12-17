package assets

import (
	"embed"
)

// FS contains the files shipped with the application.
//
//go:embed templates/*.html web/static/*.css static/* migrations/*.sql
var FS embed.FS
