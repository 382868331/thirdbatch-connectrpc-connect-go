package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo007SourceContract(t *testing.T) {
    source, err := os.ReadFile("code.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err == nil && (code < uint64(minCode) || code > uint64(maxCode)) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err == nil && (code < uint64(minCode) || code >= uint64(maxCode)) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
