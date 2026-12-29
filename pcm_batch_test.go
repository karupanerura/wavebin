package wavebin_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/karupanerura/wavebin"
)

type rawFrame []byte

func (f rawFrame) ByteSize() int { return len(f) }

func (f rawFrame) PutSamples(p []byte) {
	copy(p[:len(f)], f)
}

type countingWriter struct {
	dst    io.Writer
	writes int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.dst.Write(p)
}

func TestPCMWriterWideFrames(t *testing.T) {
	var buf bytes.Buffer
	dst := &countingWriter{dst: &buf}
	w := wavebin.PCMWriter[rawFrame]{W: dst}
	if n, err := w.WriteSamples(); n != 0 || err != nil || dst.writes != 0 {
		t.Fatalf("empty input: n=%d err=%v writes=%d", n, err, dst.writes)
	}
	frames := []rawFrame{{0}, {1, 2, 3, 4, 5, 6}, {7, 8, 9, 10, 11, 12, 13, 14}}
	n, err := w.WriteSamples(frames...)
	if n != 15 || err != nil || dst.writes != 1 {
		t.Fatalf("n=%d err=%v writes=%d, want 15, nil, 1", n, err, dst.writes)
	}
	if want := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}; !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("got %x, want %x", buf.Bytes(), want)
	}
}

func TestPCMWriterBatchesStereo(t *testing.T) {
	dst := &countingWriter{dst: io.Discard}
	w := wavebin.PCMWriter[wavebin.PCM16BitStereoSample]{W: dst}
	n, err := w.WriteSamples(make([]wavebin.PCM16BitStereoSample, 1024)...)
	if n != 4096 || err != nil || dst.writes != 1 {
		t.Fatalf("n=%d err=%v writes=%d, want 4096, nil, 1", n, err, dst.writes)
	}
}

func TestPCMWriterLargeBatches(t *testing.T) {
	frame := rawFrame(bytes.Repeat([]byte{0x12, 0x34, 0x56}, math.MaxUint16/3))
	var buf bytes.Buffer
	dst := &countingWriter{dst: &buf}
	w := wavebin.PCMWriter[rawFrame]{W: dst}
	n, err := w.WriteSamples(frame, frame)
	if n != 2*math.MaxUint16 || err != nil || dst.writes != 2 {
		t.Fatalf("n=%d err=%v writes=%d", n, err, dst.writes)
	}
	if !bytes.Equal(buf.Bytes(), bytes.Repeat(frame, 2)) {
		t.Fatal("frames changed across the batch boundary")
	}

	w.W = shortWriter{io.ErrClosedPipe}
	if n, err := w.WriteSamples(frame, frame); n != math.MaxUint16-1 || err != io.ErrClosedPipe {
		t.Errorf("first batch failure: n=%d err=%v", n, err)
	}
}

type shortWriter struct{ err error }

func (w shortWriter) Write(p []byte) (int, error) {
	return len(p) - 1, w.err
}

func TestPCMWriterShortWrite(t *testing.T) {
	for _, err := range []error{nil, io.ErrClosedPipe} {
		w := wavebin.PCMWriter[wavebin.PCM16BitStereoSample]{W: shortWriter{err}}
		n, got := w.WriteSamples(wavebin.PCM16BitStereoSample{})
		want := err
		if want == nil {
			want = io.ErrShortWrite
		}
		if n != 3 || !errors.Is(got, want) {
			t.Errorf("n=%d err=%v, want 3, %v", n, got, want)
		}
	}
}

type invalidFrame int

func (s invalidFrame) ByteSize() int   { return int(s) }
func (invalidFrame) PutSamples([]byte) { panic("cannot encode an invalid frame") }

func TestPCMWriterInvalidFrameSize(t *testing.T) {
	w := wavebin.PCMWriter[invalidFrame]{W: io.Discard}
	for _, size := range []invalidFrame{-1, 0, math.MaxInt} {
		if n, err := w.WriteSamples(size); n != 0 || err == nil {
			t.Errorf("size %d: n=%d err=%v, want zero bytes and an error", size, n, err)
		}
	}
}

func BenchmarkPCMWriterStereo(b *testing.B) {
	samples := make([]wavebin.PCM16BitStereoSample, 1024)
	dst := &countingWriter{dst: io.Discard}
	w := wavebin.PCMWriter[wavebin.PCM16BitStereoSample]{W: dst}
	b.SetBytes(int64(len(samples) * 4))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := w.WriteSamples(samples...); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(dst.writes)/float64(b.N), "writes/op")
}
