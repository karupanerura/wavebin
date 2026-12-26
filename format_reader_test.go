package wavebin_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/karupanerura/riffbin"
	"github.com/karupanerura/wavebin"
)

func parseFormatPayload(payload []byte) (wavebin.FormatChunk, error) {
	chunk := &riffbin.RIFFChunk{
		FormType: [4]byte{'W', 'A', 'V', 'E'},
		Payload: []riffbin.Chunk{
			&riffbin.OnMemorySubChunk{ID: [4]byte{'f', 'm', 't', ' '}, Payload: payload},
			&riffbin.OnMemorySubChunk{ID: [4]byte{'d', 'a', 't', 'a'}},
		},
	}
	format, _, _, _, err := wavebin.ParseWaveRIFF(chunk, false)
	return format, err
}

func TestFormatChunkSizes(t *testing.T) {
	for _, size := range []int{0, 13, 15, 17} {
		if _, err := parseFormatPayload(make([]byte, size)); !errors.Is(err, wavebin.ErrUnexpectedChunkSize) {
			t.Errorf("size %d: got %v, want ErrUnexpectedChunkSize", size, err)
		}
	}
	if _, err := parseFormatPayload(make([]byte, 14)); err == nil {
		t.Fatal("accepted legacy format without channels")
	}
	legacy := make([]byte, 14)
	legacy[2], legacy[12] = 2, 4
	format, err := parseFormatPayload(legacy)
	if err != nil || format.SignificantBitsPerSample() != 16 {
		t.Fatalf("legacy format: %v, %v", format, err)
	}
}

func TestFormatExtensionBounds(t *testing.T) {
	for _, tt := range []struct {
		suffix, want []byte
	}{
		{nil, nil},
		{[]byte{0, 0}, nil},
		{[]byte{22, 0}, nil},
		{[]byte{22, 0, 1, 2}, []byte{1, 2}},
		{[]byte{1, 0, 1, 2}, []byte{1}},
		{append([]byte{22, 0}, make([]byte, 22)...), make([]byte, 22)},
	} {
		format, err := parseFormatPayload(append(make([]byte, 16), tt.suffix...))
		if err != nil {
			t.Errorf("suffix %v: %v", tt.suffix, err)
		} else if got := format.ExtraField(); !bytes.Equal(got, tt.want) {
			t.Errorf("suffix %v: got %v, want %v", tt.suffix, got, tt.want)
		}
	}
}

func TestFormatExtensionReadError(t *testing.T) {
	sentinel := errors.New("read failed")
	for _, suffix := range [][]byte{nil, {1}, {2, 0, 1}} {
		data := append(make([]byte, 16), suffix...)
		r := io.MultiReader(bytes.NewReader(data), iotest.ErrReader(sentinel))
		var format wavebin.ExtendedFormatChunk
		if n, err := format.ReadFrom(r); n != int64(len(data)) || !errors.Is(err, sentinel) {
			t.Errorf("suffix %v: got (%d, %v), want (%d, %v)", suffix, n, err, len(data), sentinel)
		}
	}
}

func FuzzParseWaveRIFFFormat(f *testing.F) {
	for _, size := range []int{0, 13, 14, 15, 16, 17, 18, 40} {
		f.Add(make([]byte, size))
	}
	f.Fuzz(func(t *testing.T, payload []byte) {
		_, _ = parseFormatPayload(payload)
	})
}
