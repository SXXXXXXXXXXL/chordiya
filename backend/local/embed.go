package local

import _ "embed"

//go:embed schema.sql
var schemaSQL string

//go:embed seed/songs.json
var seedSongsJSON []byte

//go:embed seed/chords.json
var seedChordsJSON []byte
