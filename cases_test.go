package main

import (
	"strings"
	"testing"
)

func TestParseCases(t *testing.T) {
	input := "; comment\n[accuracy]\ncommand=python eval.py\n\n[safety]\nname=safety-check\n"
	cases, err := parseCases(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 2 {
		t.Fatalf("got %d cases", len(cases))
	}
	if cases[0].Name != "accuracy" || cases[0].Command != "python eval.py" {
		t.Fatalf("unexpected first case: %+v", cases[0])
	}
	if cases[1].Name != "safety-check" {
		t.Fatalf("unexpected second case: %+v", cases[1])
	}
}

func TestParseCasesRejectsKeyOutsideSection(t *testing.T) {
	if _, err := parseCases(strings.NewReader("command=run\n")); err == nil {
		t.Fatal("expected error")
	}
}
