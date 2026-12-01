package gordle

import (
	"bytes"
	"testing"
)

func TestFeedback(t *testing.T) {
	var buf bytes.Buffer
	want := "Gray"

	s := New()
	s.feedback(&buf, want)
	if got := buf.String(); got != want {
		t.Errorf("Got: %v ......\n\n want: %v", got, want)
	}
}
