package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo010SourceContract(t *testing.T) {
    source, err := os.ReadFile("protobuf_util.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(segments) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(segments) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
