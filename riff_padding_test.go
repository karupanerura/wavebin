package wavebin_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/karupanerura/riffbin"
	"github.com/karupanerura/wavebin"
)

// The RIFF specification requires a padding byte after an odd-sized chunk.
// These tests verify it end to end through riffbin (>= v0.1.0).
func TestOddSizedDataChunk(t *testing.T) {
	riffHeader := []byte{
		0x52, 0x49, 0x46, 0x46, // id (RIFF)
		0x28, 0x00, 0x00, 0x00, // body size (4 + 8 + 16 + 8 + 3 + 1)
		0x57, 0x41, 0x56, 0x45, // type (WAVE)
		0x66, 0x6D, 0x74, 0x20, // id (fmt )
		0x10, 0x00, 0x00, 0x00, // body size
	}

	t.Run("CompletedWriter", func(t *testing.T) {
		samples := []byte{0x7F, 0x80, 0x7F}
		riffChunk := wavebin.CreateCompletedRIFF(
			&wavebin.ExtendedFormatChunk{
				MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
			},
			samples,
		)

		var buf bytes.Buffer
		n, err := riffbin.NewCompletedChunkWriter(&buf).Write(riffChunk)
		if err != nil {
			t.Fatal(err)
		}
		if n != int64(buf.Len()) {
			t.Errorf("n should be %d but got %d", buf.Len(), n)
		}

		expected := append(append([]byte{}, riffHeader...), pcm8MonoralFmtPayload()...)
		expected = append(expected,
			0x64, 0x61, 0x74, 0x61, // id (data)
			0x03, 0x00, 0x00, 0x00, // body size
			0x7F, 0x80, 0x7F, // samples
			0x00, // padding
		)
		if df := cmp.Diff(expected, buf.Bytes()); df != "" {
			t.Fatalf("unexpected bytes are written: %s", df)
		}

		// the padding byte must not leak into the parsed samples
		parsed, err := riffbin.ReadFull(&buf)
		if err != nil {
			t.Fatal(err)
		}
		_, _, _, sampleReader, err := wavebin.ParseWaveRIFF(parsed, false)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]byte, sampleReader.BodySize())
		if _, err := sampleReader.Read(got); err != nil {
			t.Fatal(err)
		}
		if df := cmp.Diff(samples, got); df != "" {
			t.Errorf("unexpected samples: %s", df)
		}
	})

	t.Run("SampleWriter", func(t *testing.T) {
		f, err := os.CreateTemp(t.TempDir(), "wavebin")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		w, err := wavebin.CreateSampleWriter(f, &wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
		})
		if err != nil {
			t.Fatal(err)
		}

		for _, chunk := range [][]byte{{0x7F, 0x80, 0x7F}, {0x80, 0x7F}} {
			if _, err := w.Write(chunk); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}

		got, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}

		expected := append(append([]byte{}, riffHeader...), pcm8MonoralFmtPayload()...)
		expected = append(expected,
			0x64, 0x61, 0x74, 0x61, // id (data)
			0x05, 0x00, 0x00, 0x00, // body size
			0x7F, 0x80, 0x7F, 0x80, 0x7F, // samples
			0x00, // padding
		)
		// 4 + 8 + 16 + 8 + 5 + 1
		expected[4] = 0x2A
		if df := cmp.Diff(expected, got); df != "" {
			t.Fatalf("unexpected bytes are written: %s", df)
		}

		parsed, err := riffbin.ReadFull(bytes.NewReader(got))
		if err != nil {
			t.Fatal(err)
		}
		_, _, _, sampleReader, err := wavebin.ParseWaveRIFF(parsed, false)
		if err != nil {
			t.Fatal(err)
		}
		gotSamples := make([]byte, sampleReader.BodySize())
		if _, err := sampleReader.Read(gotSamples); err != nil {
			t.Fatal(err)
		}
		if df := cmp.Diff([]byte{0x7F, 0x80, 0x7F, 0x80, 0x7F}, gotSamples); df != "" {
			t.Errorf("unexpected samples: %s", df)
		}
	})
}
