package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	indexURL      = "https://www.rfc-editor.org/rfc-index.xml"
	errataURL     = "https://www.rfc-editor.org/api/v1/errata.json"
	protocolURL   = "https://www.iana.org/assignments/protocol-numbers/protocol-numbers-1.csv"
	documentsFile = "catalog/documents.json"
	relationsFile = "catalog/relationships.json"
	errataFile    = "errata/index.json"
	sourcesFile   = "catalog/sources.json"
	protocolFile  = "iana/protocol-numbers.csv"
	manifestFile  = "SHA256SUMS"
)

// Approving a new original requires a rights decision in SOURCES.md and a
// reviewed digest. Neither a feed update nor the manifest can change this pin.
var originals = map[string]string{
	"rfc8200": "371ae3f133d562db5d6385e6def4ca9914c4f831be228ea7779fd28799c2f490",
	"rfc9293": "6d9ac8be4b0286f8c3d337addf442b2eb6a9b14e1366594ea7fbc273f93dc2d9",
}

func rfcFile(id string) string { return "rfc/" + id + ".txt" }
func rfcURL(id string) string  { return "https://www.rfc-editor.org/" + rfcFile(id) }
func trackerURL(id string) string {
	return "https://datatracker.ietf.org/api/v1/doc/document/" + id + "/?format=json"
}

func endpoints() []string {
	urls := []string{indexURL, errataURL, protocolURL}
	for id := range originals {
		urls = append(urls, rfcURL(id), trackerURL(id))
	}
	slices.Sort(urls)
	return urls
}

func checkSources(s snapshot, sources []Source, ids map[string]bool) error {
	urls := endpoints()
	if len(sources) != len(urls) {
		return fmt.Errorf("unexpected number of sources")
	}
	sums := map[string]string{}
	for i, src := range sources {
		if src.URL != urls[i] || !hashRE.MatchString(src.SHA256) {
			return fmt.Errorf("invalid source for %s", urls[i])
		}
		sums[src.URL] = src.SHA256
	}
	for id, pin := range originals {
		if !ids[id] || sums[rfcURL(id)] != pin || digest(s[rfcFile(id)]) != pin {
			return fmt.Errorf("missing or changed pinned original %s", id)
		}
	}
	if sums[protocolURL] != digest(s[protocolFile]) {
		return fmt.Errorf("IANA data does not match source hash")
	}
	return nil
}

func download(url string) ([]byte, error) {
	client := http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	const limit = 64 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("%s exceeds the download limit", url)
	}
	return body, textFile(url, body)
}

// Encode one row per line for small, readable changes to large catalogs.
func rowsJSON[T any](rows []T) []byte {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, row := range rows {
		if i > 0 {
			b.WriteString(",\n")
		}
		data, err := json.Marshal(row)
		if err != nil {
			panic(err)
		} // Only fixed structs of strings and integers.
		b.WriteString("  ")
		b.Write(data)
	}
	b.WriteString("\n]\n")
	return b.Bytes()
}

// Fetch all inputs before touching the working tree. Only fixed endpoints
// are requested. Feed data cannot supply a destination path or URL.
func refresh(old snapshot, fetch func(string) ([]byte, error)) (snapshot, error) {
	next := maps.Clone(old)
	data := map[string][]byte{}
	var sources []Source
	for _, url := range endpoints() {
		content, err := fetch(url)
		if err != nil {
			return nil, err
		}
		data[url] = content
		sources = append(sources, Source{url, digest(content)})
	}
	docs, relations, err := parseIndex(data[indexURL])
	if err != nil {
		return nil, err
	}
	errata, err := parseErrata(data[errataURL])
	if err != nil {
		return nil, err
	}
	for _, doc := range docs {
		if _, ok := originals[doc.ID]; !ok {
			continue
		}
		if err := checkTracker(data[trackerURL(doc.ID)], doc); err != nil {
			return nil, err
		}
		next[rfcFile(doc.ID)] = data[rfcURL(doc.ID)]
	}
	next[documentsFile] = rowsJSON(docs)
	next[relationsFile] = rowsJSON(relations)
	next[errataFile] = rowsJSON(errata)
	next[protocolFile] = data[protocolURL]
	next[sourcesFile] = rowsJSON(sources)
	if _, err := next.catalog(); err != nil {
		return nil, err
	}
	// Both feeds are cumulative. A truncated but parseable response must
	// never silently remove previously indexed records.
	if err := preventLoss(old, docs, errata); err != nil {
		return nil, err
	}
	return next, nil
}

func preventLoss(old snapshot, docs []Document, errata []Erratum) error {
	var priorDocs []Document
	var priorErrata []Erratum
	if err := old.decode(documentsFile, &priorDocs); err != nil {
		return err
	}
	if err := old.decode(errataFile, &priorErrata); err != nil {
		return err
	}
	ids := map[string]bool{}
	for _, d := range docs {
		ids[d.ID] = true
	}
	for _, d := range priorDocs {
		if !ids[d.ID] {
			return fmt.Errorf("feed dropped %s", d.ID)
		}
	}
	seen := map[int]bool{}
	for _, e := range errata {
		seen[e.ID] = true
	}
	for _, e := range priorErrata {
		if !seen[e.ID] {
			return fmt.Errorf("feed dropped erratum %d", e.ID)
		}
	}
	return nil
}

func replaceFile(name string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".specctl-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(body); err == nil {
		err = tmp.Chmod(0644)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

func syncCatalog(old snapshot, check bool) error {
	next, err := refresh(old, download)
	if err != nil {
		return err
	}
	if maps.EqualFunc(old, next, bytes.Equal) {
		fmt.Println("Catalog is current.")
		return nil
	}
	if check {
		return fmt.Errorf("upstream data changed, run specctl sync in a clean update branch")
	}
	// Write the manifest last. Interruption leaves an unverified tree,
	// which must be restored before trying another update.
	for _, p := range slices.Sorted(maps.Keys(next)) {
		if !bytes.Equal(old[p], next[p]) {
			fmt.Println("Updating", p)
			if err := replaceFile(p, next[p]); err != nil {
				return err
			}
		}
	}
	return replaceFile(manifestFile, next.manifest())
}
