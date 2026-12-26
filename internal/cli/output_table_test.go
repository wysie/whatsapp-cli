package cli

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestOutputTableV1PreservesPlainLayout(t *testing.T) {
	// Human values are intentionally truncated at 50 characters before rendering.
	long := strings.Repeat("x", 45)
	rows := []struct {
		Name string `json:"name"`
		Note string `json:"note"`
	}{{"Alice", long}, {"你好", "second row"}}

	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Stdout = original; _ = r.Close(); _ = w.Close() })
	os.Stdout = w
	err = outputTable(rows, nil)
	os.Stdout = original
	_ = w.Close()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected header and two unwrapped rows, got %q", got)
	}
	for _, text := range []string{"NAME", "NOTE", "Alice", "你好", long, "second row"} {
		if !strings.Contains(got, text) {
			t.Errorf("missing %q in %q", text, got)
		}
	}
	if strings.ContainsAny(got, "│─┌┐└┘|+") {
		t.Errorf("unexpected table borders: %q", got)
	}
	if !strings.HasPrefix(lines[0], "NAME") || !strings.HasPrefix(lines[1], "Alice") {
		t.Errorf("expected left-aligned output without leading padding: %q", got)
	}
}
