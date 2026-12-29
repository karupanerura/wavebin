package wavebin_test

import (
	"bytes"
	"io"
	"math"
	"testing"

	"github.com/karupanerura/wavebin"
)

type comparableFrame interface {
	wavebin.PCMSample
	comparable
}

func checkFrame[T comparableFrame, P wavebin.PCMSampleParser[T]](t *testing.T, sample T, parser P, wire []byte) {
	t.Helper()
	if got := sample.ByteSize(); got != len(wire) {
		t.Fatalf("ByteSize = %d, want %d", got, len(wire))
	}
	var buf bytes.Buffer
	w := wavebin.PCMWriter[T]{W: &buf}
	if n, err := w.WriteSamples(sample); err != nil || n != int64(len(wire)) || !bytes.Equal(buf.Bytes(), wire) {
		t.Fatalf("WriteSamples(%v) = %x (%d bytes, %v), want %x", sample, buf.Bytes(), n, err, wire)
	}

	r := wavebin.NewPCMReader[T](bytes.NewReader(wire), parser)
	if got, err := r.ReadSample(); err != nil || got != sample {
		t.Fatalf("ReadSample(%x) = %v, %v, want %v", wire, got, err, sample)
	}
	if _, err := r.ReadSample(); err != io.EOF {
		t.Errorf("end of data: got %v, want EOF", err)
	}
	if _, err := parser.ParseFromReader(bytes.NewReader(wire[:len(wire)-1])); err != io.ErrUnexpectedEOF {
		t.Errorf("truncated frame: got %v, want unexpected EOF", err)
	}
}

func TestPCM24BitSamples(t *testing.T) {
	for _, tc := range []struct {
		value wavebin.PCM24BitMonoralSample
		wire  []byte
	}{
		{-1 << 23, []byte{0, 0, 0x80}},
		{-2, []byte{0xfe, 0xff, 0xff}},
		{-1, []byte{0xff, 0xff, 0xff}},
		{0, []byte{0, 0, 0}},
		{1, []byte{1, 0, 0}},
		{1<<23 - 1, []byte{0xff, 0xff, 0x7f}},
	} {
		checkFrame(t, tc.value, wavebin.PCM24BitMonoralSampleParser{}, tc.wire)
	}
	checkFrame(t, wavebin.PCM24BitStereoSample{L: -1 << 23, R: 1<<23 - 1},
		wavebin.PCM24BitStereoSampleParser{}, []byte{0, 0, 0x80, 0xff, 0xff, 0x7f})
}

func TestPCM32BitSamples(t *testing.T) {
	checkFrame(t, wavebin.PCM32BitMonoralSample(-2),
		wavebin.PCM32BitMonoralSampleParser{}, []byte{0xfe, 0xff, 0xff, 0xff})
	checkFrame(t, wavebin.PCM32BitStereoSample{L: math.MinInt32, R: math.MaxInt32},
		wavebin.PCM32BitStereoSampleParser{}, []byte{0, 0, 0, 0x80, 0xff, 0xff, 0xff, 0x7f})
}

func TestIEEEFloat32BitSamples(t *testing.T) {
	checkFrame(t, wavebin.IEEEFloat32BitMonoralSample(-0.5),
		wavebin.IEEEFloat32BitMonoralSampleParser{}, []byte{0, 0, 0, 0xbf})
	checkFrame(t, wavebin.IEEEFloat32BitStereoSample{L: -1, R: 1},
		wavebin.IEEEFloat32BitStereoSampleParser{}, []byte{0, 0, 0x80, 0xbf, 0, 0, 0x80, 0x3f})

	// A negative zero and a NaN with a payload must survive a read/write cycle.
	wire := []byte{0, 0, 0, 0x80, 0x45, 0x23, 0xc1, 0x7f}
	sample, err := (wavebin.IEEEFloat32BitStereoSampleParser{}).ParseFromReader(bytes.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	got := make([]byte, sample.ByteSize())
	sample.PutSamples(got)
	if !bytes.Equal(got, wire) {
		t.Errorf("encoded %x, want %x", got, wire)
	}
}
