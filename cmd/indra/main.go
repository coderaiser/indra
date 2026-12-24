package main

import (
	"os"

	indra "coderaiser/indra"
)

func main() {
	os.Exit(indra.Code(indra.Indra(Registry, os.Args[1:], os.Stdout)))
}
