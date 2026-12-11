package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestV22QuestionsCannotLeakIntoDefaultReport(t *testing.T) {
	b, err := json.Marshal(Report{V22Questions: []V22Question{{SourceID: "private-source", Line: 987.5}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "private-source") || strings.Contains(string(b), "987.5") {
		t.Fatal("private question escaped into report")
	}
}
