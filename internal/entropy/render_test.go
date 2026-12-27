package entropy

import (
	"bytes"
	"testing"
)

func TestEmbeddedIndexContainsDataPlaceholder(t *testing.T) {
	if !bytes.Contains(index, []byte(ToReplace)) {
		t.Fatalf("embedded index.html is missing data placeholder %q", ToReplace)
	}
}
