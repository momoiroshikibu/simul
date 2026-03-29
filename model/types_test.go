package model

import "testing"

func TestConflictRequiresHuman(t *testing.T) {
    if !(Conflict{NeedsHuman: true}).RequiresHuman() {
        t.Fatal("expected human review requirement")
    }
    if (Conflict{NeedsHuman: false}).RequiresHuman() {
        t.Fatal("did not expect human review requirement")
    }
}
