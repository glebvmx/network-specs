package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func repository(t *testing.T) (snapshot, *Catalog) {
	t.Helper()
	s, c, err := load(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

func TestCommittedSnapshot(t *testing.T) {
	s, c := repository(t)
	for name, data := range map[string][]byte{
		documentsFile: rowsJSON(c.Documents), relationsFile: rowsJSON(c.Relationships),
		errataFile: rowsJSON(c.Errata), sourcesFile: rowsJSON(c.Sources),
	} {
		if !bytes.Equal(data, s[name]) {
			t.Errorf("non-canonical %s", name)
		}
	}
	if len(c.Documents) < 9800 || len(c.Errata) < 8300 || len(c.Relationships) < 3700 {
		t.Fatal("incomplete snapshot")
	}
	for _, tc := range []struct{ args, want string }{
		{"search rstp", "RSTP-ROLES"},
		{"show rfc9293", "rfc/rfc9293.txt"},
		{"coverage l2", "RSTP-HANDSHAKE"},
		{"dependencies rfc8200", "rfc8200 obsoletes rfc2460"},
		{"outdated rfc2460", "rfc2460 obsoleted-by rfc8200"},
	} {
		var out strings.Builder
		if err := query(&out, c, strings.Fields(tc.args)); err != nil || !strings.Contains(out.String(), tc.want) {
			t.Errorf("%s: %q, %v", tc.args, out.String(), err)
		}
	}
}

func TestCorruptedSnapshot(t *testing.T) {
	s, _ := repository(t)
	files := fstest.MapFS{manifestFile: {Data: s.manifest()}}
	for name, b := range s {
		files[name] = &fstest.MapFile{Data: b}
	}
	files[documentsFile] = &fstest.MapFile{Data: []byte("[]")}
	if _, _, err := load(files); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("manifest check: %v", err)
	}
	for name, content := range map[string]string{
		rfcFile("rfc8200"):       "modified original",
		relationsFile:            `[{"from":"rfc8200","type":"updates","to":"rfc9999999"}]`,
		errataFile:               `[{"id":1,"rfc":"rfc8200","status":"Accepted","type":"Technical"}]`,
		"requirements/rstp.json": strings.Replace(string(s["requirements/rstp.json"]), `"proof": null`, `"proof": {}`, 1),
		sourcesFile:              strings.Replace(string(s[sourcesFile]), "www.rfc-editor.org", "example.org", 1),
		protocolFile:             "Decimal,Name\n1,x",
	} {
		bad := maps.Clone(s)
		bad[name] = []byte(content)
		if _, err := bad.catalog(); err == nil {
			t.Errorf("accepted invalid data in %s", name)
		}
	}
}

func TestTextOnly(t *testing.T) {
	for _, file := range []struct {
		name, data string
		mode       fs.FileMode
	}{
		{"notes.pdf", "Hello", 0}, {"notes.md", "%PDF-" + "1.7", 0}, {"notes.md", "x\x00y", 0},
		{"notes.md", "target", fs.ModeSymlink}, {"rfc/rfc123.txt", "unapproved", 0},
		{"ieee/copy.txt", "copied", 0}, {"iana/extra.csv", "unapproved", 0},
	} {
		if _, err := readTree(fstest.MapFS{file.name: {Data: []byte(file.data), Mode: file.mode}}); err == nil {
			t.Errorf("accepted %q", file.name)
		}
	}
}

func TestProtocolNumbers(t *testing.T) {
	if err := checkProtocolNumbers([][]string{{"0"}, {"1-254"}, {"255"}}); err != nil {
		t.Fatal(err)
	}
	for _, rows := range [][][]string{
		{{"0"}}, {{"0-254"}}, {{"0-127"}, {"129-255"}},
		{{"0-150"}, {"150-255"}}, {{"0-255"}, {"0"}},
		{{"255-0"}}, {{"0-256"}}, {{"0-255-"}}, {{"-1"}}, {{"x"}},
	} {
		if checkProtocolNumbers(rows) == nil {
			t.Errorf("accepted invalid registry %v", rows)
		}
	}
}

func TestIndependentEvidence(t *testing.T) {
	sha := strings.Repeat("a", 40)
	const base = "https://github.com/example/project/blob/"
	e := &Evidence{Symbol: "timer", SHA: sha, URL: base + sha + "/model#L1", CI: "https://example.org/runs/1"}
	r := Requirement{ID: "timer", Implementation: e}
	if err := r.validateEvidence(); err != nil {
		t.Fatal(err)
	}
	r.SourceReview = e
	if r.validateEvidence() == nil {
		t.Error("review without clause")
	}
	r.Clause = "13"
	for _, bad := range []string{
		base + "main/model#" + sha, base + "main/model?ref=" + sha,
		base + "main/blob/" + sha + "/model", base + sha + "/../main/model",
		"https://example.org/group/project/-/blob/main/model#" + sha,
	} {
		e.URL = bad
		if r.validateEvidence() == nil {
			t.Errorf("accepted mutable artifact %s", bad)
		}
	}
	e.URL = "https://example.org/group/subgroup/project/-/blob/" + sha + "/model"
	if err := r.validateEvidence(); err != nil {
		t.Fatal(err)
	}
	e.SHA = strings.Repeat("b", 40)
	if r.validateEvidence() == nil {
		t.Error("artifact for a different SHA")
	}
}

func TestRepeatSync(t *testing.T) {
	old, c := repository(t)
	// A compact, deterministic feed exercises the real pin checks offline.
	old[documentsFile] = []byte("[]")
	old[errataFile] = []byte("[]")
	data := map[string][]byte{
		indexURL:    []byte("<rfc-index>" + editorFixture("8200", "") + editorFixture("9293", "<updates><doc-id>RFC8200</doc-id></updates>") + "</rfc-index>"),
		errataURL:   []byte(`[{"errata_id":"1","doc-id":"RFC8200","errata_status_code":"Verified","errata_type_code":"Technical"}]`),
		protocolURL: old[protocolFile],
	}
	for id := range originals {
		data[rfcURL(id)] = old[rfcFile(id)]
		data[trackerURL(id)] = []byte(fmt.Sprintf(`{"name":%q,"rfc":%q,"stream":"/api/v1/name/streamname/ietf/","std_level":"/api/v1/name/stdlevelname/std/"}`, id, id[3:]))
	}
	fetch := func(url string) ([]byte, error) {
		if data[url] == nil {
			return nil, errors.New("unexpected URL")
		}
		return data[url], nil
	}
	a, err := refresh(old, fetch)
	if err != nil {
		t.Fatal(err)
	}
	b, err := refresh(a, fetch)
	if err != nil || !maps.EqualFunc(a, b, bytes.Equal) || !bytes.Equal(a.manifest(), b.manifest()) {
		t.Fatalf("sync changed a repeated input: %v", err)
	}
	if err := preventLoss(a, c.Documents[:1], c.Errata); err == nil {
		t.Error("truncated feed accepted")
	}
	before := slices.Clone(a.manifest())
	data[protocolURL] = []byte("Decimal,Keyword,Protocol,IPv6 Extension Header,Reference\n0,HOPOPT,IPv6 Hop-by-Hop Option,Y,[RFC 8200]\n")
	if _, err := refresh(a, fetch); err == nil || !strings.Contains(err.Error(), "missing IANA") {
		t.Errorf("truncated registry with valid new digest: %v", err)
	}
	data[protocolURL] = old[protocolFile]
	data[rfcURL("rfc8200")] = []byte("changed upstream")
	if _, err := refresh(a, fetch); err == nil {
		t.Error("accepted new bytes under old pin")
	}
	delete(data, indexURL)
	if _, err := refresh(a, fetch); err == nil {
		t.Error("accepted missing input")
	}
	if !bytes.Equal(before, a.manifest()) {
		t.Error("mutated input after failed refresh")
	}
}
