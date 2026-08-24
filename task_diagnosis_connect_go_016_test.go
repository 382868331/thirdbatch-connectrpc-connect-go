package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisConnectGo016SourceContract(t *testing.T) {
    source, err := os.ReadFile("envelope.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if e.offset < 5 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if e.offset <= 5 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
