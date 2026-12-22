package progressbar

import (
	"errors"
	"io"
	"testing"
)

type detailWriter struct {
	err error
}

func (w *detailWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return io.Discard.Write(p)
}

func TestAddDetailReturnsWriteError(t *testing.T) {
	writer := &detailWriter{}
	bar := NewOptions(10, OptionSetWriter(writer), OptionSetMaxDetailRow(2))
	if err := bar.AddDetail("first item"); err != nil {
		t.Fatal(err)
	}

	writer.err = errors.New("output closed")
	if err := bar.AddDetail("second item"); !errors.Is(err, writer.err) {
		t.Fatalf("AddDetail returned %v, want %v", err, writer.err)
	}
}
