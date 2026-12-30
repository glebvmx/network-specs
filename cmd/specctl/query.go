package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

func query(w io.Writer, c *Catalog, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command")
	}
	cmd := args[0]
	id := strings.ToLower(strings.TrimSpace(strings.Join(args[1:], " ")))
	if cmd == "search" && id != "" {
		return searchCatalog(w, c, id)
	}
	if cmd == "outdated" && len(args) == 1 {
		return showRelations(w, c, "", true)
	}
	if len(args) != 2 || id == "" {
		return fmt.Errorf("expected search <terms>, show <id>, dependencies <rfc>, coverage <layer> or outdated [rfc]")
	}
	switch cmd {
	case "coverage":
		return showCoverage(w, c, id)
	case "show":
		return showRecord(w, c, id)
	case "dependencies", "outdated":
		return showRelations(w, c, id, cmd == "outdated")
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func searchCatalog(w io.Writer, c *Catalog, term string) error {
	var lines []string
	match := func(fields ...string) {
		line := strings.Join(strings.Fields(strings.Join(fields, " ")), " ")
		if strings.Contains(strings.ToLower(line), term) {
			lines = append(lines, line)
		}
	}
	for _, d := range c.Documents {
		match(d.ID, d.Title, d.Year, d.Stream, d.Status)
	}
	for _, s := range c.IEEE {
		match(s.ID, s.Title, s.Path, s.URL)
	}
	for _, r := range c.Requirements {
		match(r.ID, r.Layer, r.Profile, r.Behavior, r.Source, r.Clause)
	}
	for _, row := range c.Protocols {
		match("IANA", strings.Join(row, " "))
	}
	if len(lines) == 0 {
		lines = append(lines, "No matches.")
	}
	slices.Sort(lines)
	_, err := fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}

func showRecord(w io.Writer, c *Catalog, id string) error {
	var out strings.Builder
	for _, d := range c.Documents {
		if d.ID != id {
			continue
		}
		fmt.Fprintf(&out, "%s  %s\n%s  %s  %s\nhttps://www.rfc-editor.org/info/%s/\n", d.ID, d.Title, d.Year, d.Stream, d.Status, d.ID)
		if hash, ok := originals[d.ID]; ok {
			fmt.Fprintf(&out, "rfc/%s.txt  SHA-256 %s\n", d.ID, hash)
		}
		verified, total := 0, 0
		for _, e := range c.Errata {
			if e.RFC == id {
				total++
				if e.Status == "Verified" {
					verified++
				}
				fmt.Fprintf(&out, "%s  %s  https://www.rfc-editor.org/errata/eid%d\n", e.Status, e.Type, e.ID)
			}
		}
		fmt.Fprintf(&out, "Verified errata %d/%d\n", verified, total)
		_, err := io.WriteString(w, out.String())
		return err
	}
	for _, s := range c.IEEE {
		if strings.EqualFold(s.ID, id) {
			_, err := fmt.Fprintf(w, "%s  %s\n%s\n%s\n", s.ID, s.Title, s.URL, s.Path)
			return err
		}
	}
	for _, r := range c.Requirements {
		if !strings.EqualFold(r.ID, id) {
			continue
		}
		clause := r.Clause
		if clause == "" {
			clause = "pending review"
		}
		fmt.Fprintf(&out, "%s  %s/%s\n%s\n%s  clause %s\n", r.ID, r.Layer, r.Profile, r.Behavior, r.Source, clause)
		for i, e := range queryEvidence(r) {
			if e == nil {
				fmt.Fprintf(&out, "%s  open\n", evidenceLabels[i])
			} else {
				fmt.Fprintf(&out, "%s  %s  %s  %s  %s\n", evidenceLabels[i], e.Symbol, e.SHA, e.URL, e.CI)
			}
		}
		_, err := io.WriteString(w, out.String())
		return err
	}
	return fmt.Errorf("unknown record %q", id)
}

// Supersession is directional. A document updated by another RFC remains
// current unless a separate obsoletes relationship says otherwise.
func showRelations(w io.Writer, c *Catalog, id string, outdated bool) error {
	if id != "" && !slices.ContainsFunc(c.Documents, func(d Document) bool { return d.ID == id }) {
		return fmt.Errorf("unknown RFC %q", id)
	}
	var lines []string
	for _, r := range c.Relationships {
		switch {
		case outdated:
			if r.Type == "obsoletes" && (id == "" || r.To == id) {
				lines = append(lines, r.To+" obsoleted-by "+r.From)
			}
		case r.From == id:
			lines = append(lines, id+" "+r.Type+" "+r.To)
		case r.To == id:
			inverse := "updated-by"
			if r.Type == "obsoletes" {
				inverse = "obsoleted-by"
			}
			lines = append(lines, id+" "+inverse+" "+r.From)
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "No matching relationships.")
	}
	slices.Sort(lines)
	_, err := fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}

var evidenceLabels = [...]string{"source_review", "implementation", "proof", "test"}

func queryEvidence(r Requirement) [4]*Evidence {
	return [4]*Evidence{r.SourceReview, r.Implementation, r.Proof, r.Test}
}

func showCoverage(w io.Writer, c *Catalog, layer string) error {
	var counts [4]int
	var rows []string
	for _, r := range c.Requirements {
		if !strings.EqualFold(r.Layer, layer) {
			continue
		}
		row := r.ID
		for i, e := range queryEvidence(r) {
			if e == nil {
				row += "\topen"
			} else {
				row += "\tlinked"
				counts[i]++
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return fmt.Errorf("no requirements for layer %q", layer)
	}
	slices.Sort(rows)
	var out strings.Builder
	fmt.Fprintln(&out, "Linked evidence only. Review each result before claiming conformance.")
	fmt.Fprintln(&out, "requirement\t"+strings.Join(evidenceLabels[:], "\t"))
	fmt.Fprintln(&out, strings.Join(rows, "\n"))
	for i, n := range counts {
		fmt.Fprintf(&out, "%s %d/%d\n", evidenceLabels[i], n, len(rows))
	}
	_, err := io.WriteString(w, out.String())
	return err
}
