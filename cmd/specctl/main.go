// Command specctl reads the network-specs repository from its root.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
)

const usage = `Usage: specctl <command> [argument]

  verify                  Check text files, pins, relationships and evidence
  search <terms>          Search metadata, requirements and protocol numbers
  show <id>               Show a document or requirement with its references
  dependencies <rfc>      List updates and replacements in both directions
  coverage <layer>        Count linked evidence by category
  outdated [rfc]          List superseded RFCs and replacements
  sync [--check]          Fetch official sources and update or compare the catalog

Run in the repository root. Only sync makes network requests.`

func load(root fs.FS) (snapshot, *Catalog, error) {
	s, err := readTree(root)
	if err != nil {
		return nil, nil, err
	}
	sums, err := fs.ReadFile(root, manifestFile)
	if err != nil {
		return nil, nil, err
	}
	if !bytes.Equal(sums, s.manifest()) {
		return nil, nil, fmt.Errorf("data file set or SHA-256 mismatch, inspect %s and the working tree", manifestFile)
	}
	c, err := s.catalog()
	return s, c, err
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Println(usage)
		return nil
	}
	s, c, err := load(os.DirFS("."))
	if err != nil {
		return err
	}
	switch args[0] {
	case "sync":
		if len(args) > 2 || (len(args) == 2 && args[1] != "--check") {
			return fmt.Errorf("usage: specctl sync [--check]")
		}
		return syncCatalog(s, len(args) == 2)
	case "verify":
		if len(args) != 1 {
			return fmt.Errorf("usage: specctl verify")
		}
		fmt.Printf("Verified %d data files, %d RFCs, %d relationships, %d errata, %d requirements.\n", len(s), len(c.Documents), len(c.Relationships), len(c.Errata), len(c.Requirements))
		return nil
	default:
		return query(os.Stdout, c, args)
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "specctl:", err)
		os.Exit(1)
	}
}
