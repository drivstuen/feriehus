package main

import "embed"

//go:embed all:template
var templateFS embed.FS

//go:embed data/apartments.json
var apartmentsJSON []byte
