package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RFC Editor current-status values and the corresponding Datatracker slugs.
// Some early RFCs have no assigned standards level.
var trackerLevels = map[string]string{
	"INTERNET STANDARD":     "std",
	"DRAFT STANDARD":        "ds",
	"PROPOSED STANDARD":     "ps",
	"BEST CURRENT PRACTICE": "bcp",
	"INFORMATIONAL":         "inf",
	"EXPERIMENTAL":          "exp",
	"HISTORIC":              "hist",
	"UNKNOWN":               "",
}

func validRFCStatus(value string) bool {
	_, ok := trackerLevels[value]
	return ok
}

func validErrataStatus(value string) bool {
	switch value {
	case "Verified", "Reported", "Rejected", "Held for Document Update":
		return true
	}
	return false
}

func editorID(raw string) (string, error) {
	number, ok := strings.CutPrefix(strings.TrimSpace(raw), "RFC")
	n, err := strconv.ParseUint(number, 10, 32)
	if !ok || err != nil || n == 0 {
		return "", fmt.Errorf("invalid RFC Editor document ID %q", raw)
	}
	return "rfc" + strconv.FormatUint(n, 10), nil
}

type editorLinks struct {
	IDs []string `xml:"doc-id"`
}

type editorEntry struct {
	ID        string        `xml:"doc-id"`
	Title     string        `xml:"title"`
	Status    string        `xml:"current-status"`
	Stream    string        `xml:"stream"`
	Year      string        `xml:"date>year"`
	Updates   []editorLinks `xml:"updates"`
	Obsoletes []editorLinks `xml:"obsoletes"`
}

func parseIndex(data []byte) ([]Document, []Relation, error) {
	var index struct {
		XMLName xml.Name      `xml:"rfc-index"`
		Entries []editorEntry `xml:"rfc-entry"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&index); err != nil {
		return nil, nil, fmt.Errorf("RFC index: %w", err)
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		text, ok := token.(xml.CharData)
		if err != nil || !ok || len(bytes.TrimSpace(text)) != 0 {
			return nil, nil, fmt.Errorf("unexpected data after RFC index")
		}
	}
	if len(index.Entries) == 0 {
		return nil, nil, fmt.Errorf("empty RFC index")
	}

	docs := make([]Document, 0, len(index.Entries))
	seen := make(map[string]bool, len(index.Entries))
	links := []Relation{}
	for _, entry := range index.Entries {
		id, err := editorID(entry.ID)
		if err != nil {
			return nil, nil, err
		}
		if seen[id] {
			return nil, nil, fmt.Errorf("duplicate document %s", id)
		}
		seen[id] = true
		doc := Document{
			ID:     id,
			Title:  strings.TrimSpace(entry.Title),
			Status: strings.TrimSpace(entry.Status),
			Stream: strings.TrimSpace(entry.Stream),
			Year:   strings.TrimSpace(entry.Year),
		}
		year, err := strconv.ParseUint(doc.Year, 10, 16)
		if doc.Title == "" || doc.Stream == "" || !validRFCStatus(doc.Status) ||
			err != nil || len(doc.Year) != 4 || year < 1000 {
			return nil, nil, fmt.Errorf("invalid RFC index metadata for %s", id)
		}
		docs = append(docs, doc)

		// Only store forward links. Reverse links are derived at query time.
		for kind, groups := range map[string][]editorLinks{"updates": entry.Updates, "obsoletes": entry.Obsoletes} {
			for _, group := range groups {
				if len(group.IDs) == 0 {
					return nil, nil, fmt.Errorf("%s: empty %s relation", id, kind)
				}
				for _, raw := range group.IDs {
					target, err := editorID(raw)
					if err != nil {
						return nil, nil, fmt.Errorf("%s %s: %w", id, kind, err)
					}
					links = append(links, Relation{From: id, Type: kind, To: target})
				}
			}
		}
	}
	slices.SortFunc(docs, func(a, b Document) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(links, func(a, b Relation) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Type, b.Type), cmp.Compare(a.To, b.To))
	})
	for i, link := range links {
		if link.From == link.To || !seen[link.To] || (i > 0 && links[i-1] == link) {
			return nil, nil, fmt.Errorf("invalid or duplicate relation %s %s %s", link.From, link.Type, link.To)
		}
	}
	return docs, links, nil
}

func parseErrata(data []byte) ([]Erratum, error) {
	// Never include free-form text, personal details or the reported correction.
	var rows []struct {
		ID     int    `json:"errata_id,string"`
		RFC    string `json:"doc-id"`
		Status string `json:"errata_status_code"`
		Type   string `json:"errata_type_code"`
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("errata must be UTF-8")
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("errata: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty errata index")
	}
	result := make([]Erratum, 0, len(rows))
	seen := make(map[int]bool, len(rows))
	for _, row := range rows {
		id, err := editorID(row.RFC)
		if err != nil {
			return nil, fmt.Errorf("erratum %d: %w", row.ID, err)
		}
		if row.ID <= 0 || seen[row.ID] || !validErrataStatus(row.Status) ||
			(row.Type != "Editorial" && row.Type != "Technical") {
			return nil, fmt.Errorf("invalid or duplicate erratum %d", row.ID)
		}
		seen[row.ID] = true
		result = append(result, Erratum{ID: row.ID, RFC: id, Status: row.Status, Type: row.Type})
	}
	slices.SortFunc(result, func(a, b Erratum) int { return cmp.Compare(a.ID, b.ID) })
	return result, nil
}

func checkTracker(data []byte, doc Document) error {
	var record struct {
		Name   string `json:"name"`
		RFC    string `json:"rfc"`
		Stream string `json:"stream"`
		Level  string `json:"std_level"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("Datatracker %s: %w", doc.ID, err)
	}
	id, err := editorID("RFC" + record.RFC)
	if err != nil || record.Name != doc.ID || id != doc.ID {
		return fmt.Errorf("Datatracker identity mismatch for %s", doc.ID)
	}
	if doc.Stream == "" || record.Stream != "/api/v1/name/streamname/"+strings.ToLower(doc.Stream)+"/" {
		return fmt.Errorf("Datatracker stream mismatch for %s", doc.ID)
	}
	level := trackerLevels[doc.Status]
	if level == "" || record.Level != "/api/v1/name/stdlevelname/"+level+"/" {
		return fmt.Errorf("Datatracker standards level mismatch for %s", doc.ID)
	}
	return nil
}
