package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestEveryAcrobatRowIsJudgedAndWitnessed(t *testing.T) {
	for _, r := range acrobat {
		if r.v == unjudged {
			t.Errorf("%q has no verdict", r.name)
		}
		if strings.TrimSpace(r.ours) == "" {
			t.Errorf("%q is %s and names no witness", r.name, r.v)
		}
	}
}

// The denominator: the inventory read 59 rows in 14 sections. A table
// transcribed short would shrink the gap list and look like progress.
var acrobatSectionCounts = map[string]int{
	"edit pdf": 5, "comment": 4, "fill & sign": 4, "prepare form": 3,
	"protect": 3, "redact": 3, "scan & ocr": 2, "export pdf": 7,
	"organize": 4, "measure": 1, "accessibility": 3,
	"print production": 4, "page tools": 8, "other": 8,
}

func TestTheAcrobatSectionsAreAsLongAsTheyWereRead(t *testing.T) {
	got := map[string]int{}
	for _, r := range acrobat {
		got[r.section]++
	}
	total := 0
	for s, want := range acrobatSectionCounts {
		total += want
		if got[s] != want {
			t.Errorf("%s holds %d rows; the inventory had %d", s, got[s], want)
		}
	}
	for s := range got {
		if _, ok := acrobatSectionCounts[s]; !ok {
			t.Errorf("%s is a section nobody counted", s)
		}
	}
	if len(acrobat) != total || total != 59 {
		t.Errorf("%d rows in all; the inventory held %d (59)", len(acrobat), total)
	}
}

func TestTheAcrobatTally(t *testing.T) {
	want := map[verdict]int{have: 25, partly: 6, elsewhere: 6, missing: 19, declined: 3}
	got := map[verdict]int{}
	for _, r := range acrobat {
		got[r.v]++
	}
	for v, n := range want {
		if got[v] != n {
			t.Errorf("%s: %d rows, want %d", v, got[v], n)
		}
	}
}

func TestNoAcrobatRowIsListedTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range acrobat {
		if seen[r.name] {
			t.Errorf("%q appears twice", r.name)
		}
		seen[r.name] = true
	}
}

// ⛔ THE TWO TABLES CANNOT DRIFT: a linked row names BentoPDF rows that exist,
// and carries their verdict. Both directions are asserted -- a link to a row
// that is not there would pass an agreement loop that skipped unknown names.
func TestAcrobatRowsAgreeWithBentoPDF(t *testing.T) {
	bento := map[string]verdict{}
	for _, b := range tools {
		bento[b.name] = b.v
	}
	links := 0
	for _, r := range acrobat {
		for _, name := range r.bg {
			links++
			bv, ok := bento[name]
			if !ok {
				t.Errorf("%q links BentoPDF row %q, which does not exist", r.name, name)
				continue
			}
			if bv != r.v {
				t.Errorf("%q is %s but BentoPDF's %q is %s", r.name, r.v, name, bv)
			}
		}
	}
	if links == 0 {
		t.Fatal("no row links to BentoPDF, so nothing was compared")
	}
}

// OCR is linked: since playground v0.62.0 both tables say have. The test
// fails when either row is renamed or removed, rather than passing silently.
func TestAcrobatOCRAgreesWithBentoPDF(t *testing.T) {
	var acro *acrobatTool
	var bento *tool
	for i := range acrobat {
		if acrobat[i].name == "Recognise text (searchable)" {
			acro = &acrobat[i]
		}
	}
	for i := range tools {
		if tools[i].name == "OCR PDF" {
			bento = &tools[i]
		}
	}
	if acro == nil {
		t.Fatal("the Acrobat row \"Recognise text (searchable)\" is missing or renamed")
	}
	if bento == nil {
		t.Fatal("the BentoPDF row \"OCR PDF\" is missing or renamed")
	}
	if acro.v != bento.v {
		t.Errorf("Acrobat says %s, BentoPDF says %s", acro.v, bento.v)
	}
	if len(acro.bg) != 1 || acro.bg[0] != "OCR PDF" {
		t.Errorf("the Acrobat row links %v, want [OCR PDF]", acro.bg)
	}
}

func TestTheTableFlagSelectsAcrobat(t *testing.T) {
	var out bytes.Buffer
	cmd := RootCmd()
	cmd.SetArgs([]string{"--table", "acrobat", "--only", "declined"})
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "== declined (3 of 59) ==") || !strings.Contains(s, "59 tools read from Adobe Acrobat Pro") {
		t.Errorf("unexpected output:\n%s", s)
	}
}

func TestTheDefaultTableIsStillBentoPDFAndABadTableIsRefused(t *testing.T) {
	var out bytes.Buffer
	cmd := RootCmd()
	cmd.SetArgs([]string{"--only", "declined"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "111 tools read from BentoPDF's tables") {
		t.Fatalf("default table changed: %v\n%s", err, out.String())
	}
	cmd = RootCmd()
	cmd.SetArgs([]string{"--table", "acrobt"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "is not a table") {
		t.Errorf("a word that is not a table was accepted: %v", err)
	}
}
