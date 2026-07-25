package wavebin_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/karupanerura/wavebin"
)

func TestPCM24BitSamples(t *testing.T) {
	t.Run("Monoral", func(t *testing.T) {
		for _, tt := range []struct {
			name     string
			sample   wavebin.PCM24BitMonoralSample
			expected []byte
		}{
			{"Zero", 0, []byte{0x00, 0x00, 0x00}},
			{"One", 1, []byte{0x01, 0x00, 0x00}},
			{"MinusOne", -1, []byte{0xFF, 0xFF, 0xFF}},
			{"Positive", 0x123456, []byte{0x56, 0x34, 0x12}},
			{"Min", -8388608, []byte{0x00, 0x00, 0x80}},
			{"Max", 8388607, []byte{0xFF, 0xFF, 0x7F}},
		} {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				var buf bytes.Buffer
				w := &wavebin.PCMWriter[wavebin.PCM24BitMonoralSample]{W: &buf}
				if _, err := w.WriteSamples(tt.sample); err != nil {
					t.Fatal(err)
				}
				if df := cmp.Diff(tt.expected, buf.Bytes()); df != "" {
					t.Error(df)
				}

				parsed, err := wavebin.PCM24BitMonoralSampleParser{}.ParseFromReader(&buf)
				if err != nil {
					t.Fatal(err)
				}
				if parsed != tt.sample {
					t.Errorf("should round-trip to %d but got: %d", tt.sample, parsed)
				}
			})
		}
	})
	t.Run("Stereo", func(t *testing.T) {
		var buf bytes.Buffer
		w := &wavebin.PCMWriter[wavebin.PCM24BitStereoSample]{W: &buf}

		samples := []wavebin.PCM24BitStereoSample{
			{L: -1, R: 1},
			{L: -8388608, R: 8388607},
		}
		if _, err := w.WriteSamples(samples...); err != nil {
			t.Fatal(err)
		}

		expected := []byte{
			0xFF, 0xFF, 0xFF, 0x01, 0x00, 0x00,
			0x00, 0x00, 0x80, 0xFF, 0xFF, 0x7F,
		}
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Error(df)
		}

		for _, expectedSample := range samples {
			parsed, err := wavebin.PCM24BitStereoSampleParser{}.ParseFromReader(&buf)
			if err != nil {
				t.Fatal(err)
			}
			if parsed != expectedSample {
				t.Errorf("should round-trip to %v but got: %v", expectedSample, parsed)
			}
		}
	})
	t.Run("InvalidBytes", func(t *testing.T) {
		_, err := wavebin.PCM24BitMonoralSampleParser{}.ParseFromReader(bytes.NewReader([]byte{0x00, 0x00}))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}

		_, err = wavebin.PCM24BitStereoSampleParser{}.ParseFromReader(bytes.NewReader([]byte{0x00, 0x00, 0x00, 0x00}))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}
	})
}

func TestIEEEFloat32BitSamples(t *testing.T) {
	t.Run("Monoral", func(t *testing.T) {
		for _, tt := range []struct {
			name     string
			sample   wavebin.IEEEFloat32BitMonoralSample
			expected []byte
		}{
			{"Zero", 0, []byte{0x00, 0x00, 0x00, 0x00}},
			{"One", 1.0, []byte{0x00, 0x00, 0x80, 0x3F}},
			{"MinusHalf", -0.5, []byte{0x00, 0x00, 0x00, 0xBF}},
		} {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				var buf bytes.Buffer
				w := &wavebin.PCMWriter[wavebin.IEEEFloat32BitMonoralSample]{W: &buf}
				if _, err := w.WriteSamples(tt.sample); err != nil {
					t.Fatal(err)
				}
				if df := cmp.Diff(tt.expected, buf.Bytes()); df != "" {
					t.Error(df)
				}

				parsed, err := wavebin.IEEEFloat32BitMonoralSampleParser{}.ParseFromReader(&buf)
				if err != nil {
					t.Fatal(err)
				}
				if parsed != tt.sample {
					t.Errorf("should round-trip to %v but got: %v", tt.sample, parsed)
				}
			})
		}
	})
	t.Run("Stereo", func(t *testing.T) {
		var buf bytes.Buffer
		w := &wavebin.PCMWriter[wavebin.IEEEFloat32BitStereoSample]{W: &buf}

		sample := wavebin.IEEEFloat32BitStereoSample{L: 1.0, R: -0.5}
		if _, err := w.WriteSamples(sample); err != nil {
			t.Fatal(err)
		}

		expected := []byte{
			0x00, 0x00, 0x80, 0x3F,
			0x00, 0x00, 0x00, 0xBF,
		}
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Error(df)
		}

		parsed, err := wavebin.IEEEFloat32BitStereoSampleParser{}.ParseFromReader(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if parsed != sample {
			t.Errorf("should round-trip to %v but got: %v", sample, parsed)
		}
	})
	t.Run("InvalidBytes", func(t *testing.T) {
		_, err := wavebin.IEEEFloat32BitMonoralSampleParser{}.ParseFromReader(bytes.NewReader([]byte{0x00}))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}

		_, err = wavebin.IEEEFloat32BitStereoSampleParser{}.ParseFromReader(bytes.NewReader([]byte{0x00, 0x00, 0x00, 0x00}))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}
	})
}

type hugeTestSample struct{}

func (hugeTestSample) PutSamples(p []byte) {
	for i := 0; i < 100; i++ {
		p[i] = 0xAB
	}
}

func (hugeTestSample) ByteSize() int {
	return 100
}

// The writer used to panic for samples wider than its internal buffer.
func TestPCMWriterWideSamples(t *testing.T) {
	t.Run("24BitStereo", func(t *testing.T) {
		var buf bytes.Buffer
		w := &wavebin.PCMWriter[wavebin.PCM24BitStereoSample]{W: &buf}

		samples := make([]wavebin.PCM24BitStereoSample, 100)
		for i := range samples {
			samples[i] = wavebin.PCM24BitStereoSample{L: -1, R: 1}
		}
		if _, err := w.WriteSamples(samples...); err != nil {
			t.Fatal(err)
		}

		expected := bytes.Repeat([]byte{0xFF, 0xFF, 0xFF, 0x01, 0x00, 0x00}, 100)
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Error(df)
		}
	})
	t.Run("Float32Stereo", func(t *testing.T) {
		var buf bytes.Buffer
		w := &wavebin.PCMWriter[wavebin.IEEEFloat32BitStereoSample]{W: &buf}

		samples := make([]wavebin.IEEEFloat32BitStereoSample, 100)
		for i := range samples {
			samples[i] = wavebin.IEEEFloat32BitStereoSample{L: 1.0, R: -0.5}
		}
		if _, err := w.WriteSamples(samples...); err != nil {
			t.Fatal(err)
		}

		expected := bytes.Repeat([]byte{0x00, 0x00, 0x80, 0x3F, 0x00, 0x00, 0x00, 0xBF}, 100)
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Error(df)
		}
	})
	t.Run("LargerThanInternalBuffer", func(t *testing.T) {
		var buf bytes.Buffer
		w := &wavebin.PCMWriter[hugeTestSample]{W: &buf}

		if _, err := w.WriteSamples(hugeTestSample{}, hugeTestSample{}, hugeTestSample{}); err != nil {
			t.Fatal(err)
		}

		expected := bytes.Repeat([]byte{0xAB}, 300)
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Error(df)
		}
	})
}
