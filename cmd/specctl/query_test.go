package main

import (
	"strings"
	"testing"
)

func TestOfflineQueries(t *testing.T) {
	c := &Catalog{
		Documents: []Document{{ID: "rfc8200", Title: "IPv6"}, {ID: "rfc2460"}, {ID: "rfc9999"}},
		Relationships: []Relation{
			{From: "rfc9999", Type: "updates", To: "rfc8200"},
			{From: "rfc8200", Type: "obsoletes", To: "rfc2460"},
		},
		Errata: []Erratum{
			{ID: 123, RFC: "rfc8200", Status: "Verified"},
			{ID: 124, RFC: "rfc8200", Status: "Reported"},
			{ID: 125, RFC: "rfc2460", Status: "Verified"},
		},
		IEEE:      []Standard{{ID: "ieee802.1q-2022", Title: "Bridges", Path: "ieee/802.1Q.md"}},
		Protocols: [][]string{{"6", "TCP", "Transmission Control", "", "[RFC 9293]"}},
		Requirements: []Requirement{
			{ID: "RSTP-ROLES", Layer: "l2", Profile: "rstp", Source: "ieee802.1q-2022", Test: &Evidence{Symbol: "TestRole"}},
			{ID: "RSTP-TIMERS", Layer: "l2", Profile: "rstp"},
			{ID: "NDP", Layer: "l3"},
		},
	}
	for _, tt := range []struct {
		command string
		want    []string
	}{
		{"search RsTp", []string{"RSTP-ROLES", "RSTP-TIMERS"}},
		{"search transmission control", []string{"IANA 6 TCP"}},
		{"search bridges", []string{"ieee802.1q-2022"}},
		{"search IPv6", []string{"rfc8200"}},
		{"show RFC8200", []string{"rfc/rfc8200.txt", "Verified errata 1/2", "/errata/eid123", "Reported"}},
		{"show IEEE802.1Q-2022", []string{"Bridges", "ieee/802.1Q.md"}},
		{"show rstp-roles", []string{"TestRole", "pending review", "proof  open"}},
		{"dependencies RFC8200", []string{"rfc8200 obsoletes rfc2460", "rfc8200 updated-by rfc9999"}},
		{"coverage L2", []string{"implementation 0/2", "proof 0/2", "test 1/2", "RSTP-ROLES\topen\topen\topen\tlinked"}},
		{"outdated", []string{"rfc2460 obsoleted-by rfc8200"}},
		{"outdated rfc8200", []string{"No matching relationships."}},
	} {
		t.Run(tt.command, func(t *testing.T) {
			var out strings.Builder
			if err := query(&out, c, strings.Fields(tt.command)); err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q in %q", want, out.String())
				}
			}
		})
	}
}

func TestInvalidQueries(t *testing.T) {
	for _, cmd := range []string{"", "search", "show missing", "coverage l5", "outdated rfc404", "dependencies rfc404", "outdated a b", "unknown x"} {
		var out strings.Builder
		if err := query(&out, &Catalog{}, strings.Fields(cmd)); err == nil {
			t.Errorf("accepted %q", cmd)
		}
	}
}
