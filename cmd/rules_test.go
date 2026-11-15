package cmd

import (
	"strings"
	"testing"

	"github.com/dvcrn/fastmail-rules-cli/jmap"
)

func TestBuildMailboxPathMap(t *testing.T) {
	inboxID := "P-F"
	mailboxes := []jmap.Mailbox{
		{ID: inboxID, Name: "Inbox"},
		{ID: "PB6qT", Name: "Dev", ParentID: &inboxID},
	}

	got := buildMailboxPathMap(mailboxes)

	if got["P-F"] != "Inbox" {
		t.Fatalf("expected Inbox path, got %q", got["P-F"])
	}
	if got["PB6qT"] != "Inbox/Dev" {
		t.Fatalf("expected Inbox/Dev path, got %q", got["PB6qT"])
	}
}

func TestResolveMailboxIDFromMapByFullPath(t *testing.T) {
	mailboxMap := map[string]string{
		"PB6qT": "Inbox/Dev",
		"PDV":   "Travel",
	}

	got, err := resolveMailboxIDFromMap(mailboxMap, "Inbox/Dev")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != "PB6qT" {
		t.Fatalf("expected PB6qT, got %q", got)
	}
}

func TestResolveMailboxIDFromMapByUniqueLeaf(t *testing.T) {
	mailboxMap := map[string]string{
		"PB6qT": "Inbox/Dev",
		"PDV":   "Travel",
	}

	got, err := resolveMailboxIDFromMap(mailboxMap, "Travel")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != "PDV" {
		t.Fatalf("expected PDV, got %q", got)
	}
}

func TestResolveMailboxIDFromMapRejectsAmbiguousLeaf(t *testing.T) {
	mailboxMap := map[string]string{
		"one": "Inbox/Dev",
		"two": "Archive/Dev",
	}

	_, err := resolveMailboxIDFromMap(mailboxMap, "Dev")
	if err == nil {
		t.Fatal("expected ambiguous mailbox error")
	}
	if !strings.Contains(err.Error(), "full mailbox path") {
		t.Fatalf("expected full path guidance, got %v", err)
	}
}
