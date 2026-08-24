package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo002SourceContract(t *testing.T) {
    source, err := os.ReadFile("envelope.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if env.Flags != 0 && env.Flags != flagEnvelopeCompressed {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if env.Flags == 0 && env.Flags != flagEnvelopeCompressed {") {
        t.Fatalf("mutated source contract is still present")
    }
}
