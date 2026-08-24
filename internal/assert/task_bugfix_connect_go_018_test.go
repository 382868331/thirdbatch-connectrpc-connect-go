package assert

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo018SourceContract(t *testing.T) {
    source, err := os.ReadFile("assert.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return true") {
        t.Fatalf("expected source contract is missing")
    }
}
