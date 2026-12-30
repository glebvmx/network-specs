package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Document struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Stream string `json:"stream"`
	Year   string `json:"year"`
}

type Relation struct {
	From string `json:"from"`
	Type string `json:"type"`
	To   string `json:"to"`
}

type Erratum struct {
	ID     int    `json:"id"`
	RFC    string `json:"rfc"`
	Status string `json:"status"`
	Type   string `json:"type"`
}

type Standard struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Path  string `json:"path"`
}

type Evidence struct {
	Symbol string `json:"symbol"`
	SHA    string `json:"sha"`
	URL    string `json:"url"`
	CI     string `json:"ci"`
}

type Requirement struct {
	ID             string    `json:"id"`
	Layer          string    `json:"layer"`
	Profile        string    `json:"profile"`
	Source         string    `json:"source"`
	Clause         string    `json:"clause"`
	Behavior       string    `json:"behavior"`
	SourceReview   *Evidence `json:"source_review"`
	Implementation *Evidence `json:"implementation"`
	Proof          *Evidence `json:"proof"`
	Test           *Evidence `json:"test"`
}

type Source struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

type Catalog struct {
	Documents     []Document
	Relationships []Relation
	Errata        []Erratum
	IEEE          []Standard
	Requirements  []Requirement
	Protocols     [][]string
	Sources       []Source
}

// Only data and profile files are included in the checksum manifest.
type snapshot map[string][]byte

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func (s snapshot) manifest() []byte {
	var names []string
	for p := range s {
		names = append(names, p)
	}
	slices.Sort(names)
	var out bytes.Buffer
	for _, name := range names {
		fmt.Fprintf(&out, "%s  %s\n", digest(s[name]), name)
	}
	return out.Bytes()
}

func textFile(name string, b []byte) error {
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 || bytes.Contains(b[:min(1024, len(b))], []byte("%PDF-")) {
		return fmt.Errorf("binary or PDF content in %s", name)
	}
	return nil
}

func readTree(root fs.FS) (snapshot, error) {
	s := snapshot{}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == ".git" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() || strings.ContainsAny(p, "\r\n\\") {
			return fmt.Errorf("unexpected file %q", p)
		}
		ext := path.Ext(p)
		dir, _, _ := strings.Cut(p, "/")
		switch dir {
		case "catalog", "errata":
			if !slices.Contains([]string{documentsFile, relationsFile, errataFile, sourcesFile, "catalog/ieee.json"}, p) {
				return fmt.Errorf("unrecognized data file %s", p)
			}
		case "ieee", "profiles":
			if ext != ".md" {
				return fmt.Errorf("only original Markdown notes allowed in %s", dir)
			}
		case "requirements":
			if ext != ".md" && ext != ".json" {
				return fmt.Errorf("unexpected requirement file %s", p)
			}
		case "rfc":
			id := strings.TrimSuffix(path.Base(p), ".txt")
			if originals[id] == "" || p != rfcFile(id) {
				return fmt.Errorf("RFC import not approved: %s", p)
			}
		case "iana":
			if p != protocolFile {
				return fmt.Errorf("IANA import not approved: %s", p)
			}
		default:
			if !slices.Contains([]string{".go", ".md", ".yml", ".yaml"}, ext) && !slices.Contains([]string{"licenses/Apache-2.0.txt", "licenses/CC-BY-4.0.txt", "go.mod", "go.sum", ".gitattributes", ".gitignore", "SHA256SUMS"}, p) {
				return fmt.Errorf("unexpected file %s", p)
			}
		}
		b, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		if err = textFile(p, b); err != nil {
			return err
		}
		switch dir {
		case "catalog", "errata", "rfc", "ieee", "iana", "profiles", "requirements":
			s[p] = b
		}
		return nil
	})
	return s, err
}

func (s snapshot) decode(p string, out any) error {
	d := json.NewDecoder(bytes.NewReader(s[p]))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("%s: trailing JSON data", p)
	}
	return nil
}

func (s snapshot) catalog() (*Catalog, error) {
	var c Catalog
	for name, dest := range map[string]any{
		documentsFile: &c.Documents, relationsFile: &c.Relationships, errataFile: &c.Errata,
		sourcesFile: &c.Sources, "catalog/ieee.json": &c.IEEE,
	} {
		if err := s.decode(name, dest); err != nil {
			return nil, err
		}
	}
	var files []string
	for name := range s {
		if strings.HasPrefix(name, "requirements/") && path.Ext(name) == ".json" {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	for _, name := range files {
		var reqs []Requirement
		if err := s.decode(name, &reqs); err != nil {
			return nil, err
		}
		c.Requirements = append(c.Requirements, reqs...)
	}
	rows, err := csv.NewReader(bytes.NewReader(s[protocolFile])).ReadAll()
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"Decimal", "Keyword", "Protocol", "IPv6 Extension Header", "Reference"}) {
		return nil, fmt.Errorf("invalid IANA protocol numbers registry")
	}
	c.Protocols = rows[1:]
	if err := checkProtocolNumbers(c.Protocols); err != nil {
		return nil, err
	}
	if err := c.validate(s); err != nil {
		return nil, err
	}
	return &c, nil
}

// Unassigned ranges are part of the registry. Every 8-bit value must
// appear exactly once, even when several numbers share a single row.
func checkProtocolNumbers(rows [][]string) error {
	var seen [256]bool
	for _, row := range rows {
		first, last, ranged := strings.Cut(row[0], "-")
		if !ranged {
			last = first
		}
		lo, err1 := strconv.ParseUint(first, 10, 8)
		hi, err2 := strconv.ParseUint(last, 10, 8)
		if err1 != nil || err2 != nil || lo > hi {
			return fmt.Errorf("invalid IANA protocol range %q", row[0])
		}
		for n := lo; n <= hi; n++ {
			if seen[n] {
				return fmt.Errorf("duplicate IANA protocol number %d", n)
			}
			seen[n] = true
		}
	}
	if n := slices.Index(seen[:], false); n >= 0 {
		return fmt.Errorf("missing IANA protocol number %d", n)
	}
	return nil
}

var (
	rfcID    = regexp.MustCompile(`^rfc[1-9][0-9]*$`)
	yearRE   = regexp.MustCompile(`^[1-9][0-9]{3}$`)
	commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)
	hashRE   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	slugRE   = regexp.MustCompile(`^[a-z0-9-]+$`)
)

func secureLink(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Path != ""
}

// The revision must be the ref of a file permalink. A SHA in the file
// name, query or line anchor does not pin a branch.
func pinnedArtifact(raw, sha string) bool {
	u, err := url.Parse(raw)
	if err != nil || !secureLink(raw) || path.Clean(u.Path) != u.Path || strings.Contains(u.Path, "\\") || strings.Count(u.Path, "/") != strings.Count(u.EscapedPath(), "/") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if strings.EqualFold(u.Hostname(), "github.com") {
		return len(parts) >= 5 && parts[2] == "blob" && parts[3] == sha
	}
	// GitLab may have several nested groups before the project.
	i := slices.Index(parts, "-")
	return i >= 2 && len(parts) >= i+4 && parts[i+1] == "blob" && parts[i+2] == sha
}

func (r Requirement) validateEvidence() error {
	if r.SourceReview != nil && strings.TrimSpace(r.Clause) == "" {
		return fmt.Errorf("%s: source review lacks a clause", r.ID)
	}
	for field, e := range map[string]*Evidence{"source_review": r.SourceReview, "implementation": r.Implementation, "proof": r.Proof, "test": r.Test} {
		if e == nil {
			continue
		}
		if strings.TrimSpace(e.Symbol) == "" || !commitRE.MatchString(e.SHA) || e.SHA == strings.Repeat("0", 40) || !pinnedArtifact(e.URL, e.SHA) || !secureLink(e.CI) {
			return fmt.Errorf("%s: incomplete or unpinned %s evidence", r.ID, field)
		}
	}
	return nil
}

func (c *Catalog) validate(s snapshot) error {
	if len(c.Documents) == 0 || len(c.Relationships) == 0 || len(c.Errata) == 0 || len(c.IEEE) == 0 || len(c.Requirements) == 0 {
		return fmt.Errorf("empty catalog component")
	}
	ids := map[string]bool{}
	for _, d := range c.Documents {
		if !rfcID.MatchString(d.ID) || ids[d.ID] || strings.TrimSpace(d.Title) == "" || d.Stream == "" || !yearRE.MatchString(d.Year) || !validRFCStatus(d.Status) {
			return fmt.Errorf("invalid or duplicate document %s", d.ID)
		}
		ids[d.ID] = true
	}
	edges := map[Relation]bool{}
	for _, r := range c.Relationships {
		if !ids[r.From] || !ids[r.To] || r.From == r.To || edges[r] || (r.Type != "updates" && r.Type != "obsoletes") {
			return fmt.Errorf("broken or duplicate relationship: %v", r)
		}
		edges[r] = true
	}
	seen := map[int]bool{}
	for _, e := range c.Errata {
		if !ids[e.RFC] || e.ID < 1 || seen[e.ID] || !validErrataStatus(e.Status) || (e.Type != "Editorial" && e.Type != "Technical") {
			return fmt.Errorf("invalid erratum %d for %s", e.ID, e.RFC)
		}
		seen[e.ID] = true
	}
	if err := checkSources(s, c.Sources, ids); err != nil {
		return err
	}
	for _, d := range c.IEEE {
		if !strings.HasPrefix(d.ID, "ieee802.") || ids[d.ID] || d.Title == "" || !strings.HasPrefix(d.URL, "https://standards.ieee.org/ieee/") || !strings.HasPrefix(d.Path, "ieee/") || !bytes.Contains(s[d.Path], []byte(d.URL)) {
			return fmt.Errorf("invalid IEEE reference %s", d.ID)
		}
		ids[d.ID] = true
	}
	reqs := map[string]bool{}
	for _, r := range c.Requirements {
		key := strings.ToLower(r.ID)
		if r.ID == "" || reqs[key] || ids[key] || !ids[r.Source] || strings.TrimSpace(r.Behavior) == "" || !slugRE.MatchString(r.Layer) || !slugRE.MatchString(r.Profile) || !bytes.Contains(s["profiles/"+r.Layer+"/"+r.Profile+".md"], []byte(r.ID)) {
			return fmt.Errorf("invalid requirement or missing profile link: %s", r.ID)
		}
		reqs[key] = true
		if err := r.validateEvidence(); err != nil {
			return err
		}
	}
	return nil
}
