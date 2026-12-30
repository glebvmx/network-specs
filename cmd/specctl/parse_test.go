package main

import (
	"slices"
	"strings"
	"testing"
)

func editorFixture(number, links string) string {
	return `<rfc-entry><doc-id>RFC` + number + `</doc-id>
<title>  Example  &amp; title  </title><stream>IETF</stream>
<date><year>2024</year></date><current-status>INTERNET STANDARD</current-status>
<publication-status>PROPOSED STANDARD</publication-status>` + links + `</rfc-entry>`
}

func TestIndexForwardEdges(t *testing.T) {
	data := `<rfc-index xmlns="https://www.rfc-editor.org/rfc-index">
<bcp-entry><doc-id>BCP1</doc-id></bcp-entry>` +
		editorFixture("2", `<updated-by><doc-id>RFC10</doc-id></updated-by>`) +
		editorFixture("10", `<updates><doc-id>RFC2</doc-id><doc-id>RFC1</doc-id></updates>
<obsoletes><doc-id>RFC0001</doc-id></obsoletes>`) +
		editorFixture("0001", "") + `</rfc-index>`
	docs, links, err := parseIndex([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 3 || docs[0].ID != "rfc1" || docs[1].ID != "rfc10" || docs[2].ID != "rfc2" {
		t.Fatalf("unexpected documents %v", docs)
	}
	if docs[0].Status != "INTERNET STANDARD" || docs[0].Title != "Example  & title" ||
		docs[0].Stream != "IETF" || docs[0].Year != "2024" {
		t.Fatalf("unexpected metadata %v", docs[0])
	}
	want := []Relation{
		{From: "rfc10", Type: "obsoletes", To: "rfc1"},
		{From: "rfc10", Type: "updates", To: "rfc1"},
		{From: "rfc10", Type: "updates", To: "rfc2"},
	}
	if !slices.Equal(links, want) {
		t.Fatalf("unexpected relations %v", links)
	}
}

func TestInvalidEditorIndex(t *testing.T) {
	first := editorFixture("1", "")
	for _, entries := range []string{
		"", "<rfc-entry>", editorFixture("0", ""), editorFixture("A", ""),
		first + editorFixture("0001", ""),
		strings.Replace(first, "INTERNET STANDARD", "PENDING", 1),
		strings.Replace(first, "2024", "20x4", 1),
		editorFixture("1", "<updates/>"),
		editorFixture("1", "<updates><doc-id>RFC1</doc-id></updates>"),
		editorFixture("1", "<obsoletes><doc-id>RFC2</doc-id></obsoletes>"),
		first + editorFixture("2", "<updates><doc-id>RFC1</doc-id><doc-id>RFC01</doc-id></updates>"),
	} {
		if _, _, err := parseIndex([]byte("<rfc-index>" + entries + "</rfc-index>")); err == nil {
			t.Errorf("accepted invalid index %q", entries)
		}
	}
}

func TestEditorErrata(t *testing.T) {
	const first = `{"errata_id":"2","doc-id":"RFC0001","errata_type_code":"Editorial","errata_status_code":"Verified","section":"free text"}`
	const second = `{"errata_id":"10","doc-id":"RFC2","errata_type_code":"Technical","errata_status_code":"Held for Document Update"}`
	rows, err := parseErrata([]byte("[" + second + "," + first + "]"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Erratum{
		{ID: 2, RFC: "rfc1", Type: "Editorial", Status: "Verified"},
		{ID: 10, RFC: "rfc2", Type: "Technical", Status: "Held for Document Update"},
	}
	if !slices.Equal(rows, want) {
		t.Fatalf("unexpected errata %v", rows)
	}
	for _, row := range []string{
		"", "{", "null", first + "," + first,
		strings.Replace(first, "Verified", "Pending", 1),
		strings.Replace(first, "Editorial", "Unknown", 1),
		strings.Replace(first, "RFC0001", "STD1", 1),
		strings.Replace(first, `"2"`, `"0"`, 1),
	} {
		if _, err := parseErrata([]byte("[" + row + "]")); err == nil {
			t.Errorf("accepted invalid errata %q", row)
		}
	}
}

func TestTrackerCrossCheck(t *testing.T) {
	doc := Document{ID: "rfc8200", Stream: "IETF", Status: "INTERNET STANDARD"}
	const record = `{"name":"rfc8200","rfc":"8200","stream":"/api/v1/name/streamname/ietf/","std_level":"/api/v1/name/stdlevelname/std/"}`
	if err := checkTracker([]byte(record), doc); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"", "{}", strings.Replace(record, "rfc8200", "rfc9293", 1),
		strings.Replace(record, `"8200"`, `"9293"`, 1),
		strings.Replace(record, "ietf/", "iab/", 1),
		strings.Replace(record, "std/", "ps/", 1),
	} {
		if err := checkTracker([]byte(bad), doc); err == nil {
			t.Errorf("accepted inconsistent Datatracker metadata %q", bad)
		}
	}
}
