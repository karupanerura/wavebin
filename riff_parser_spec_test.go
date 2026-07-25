package wavebin_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/karupanerura/riffbin"
	"github.com/karupanerura/wavebin"
)

func pcm8MonoralFmtPayload() []byte {
	return []byte{
		0x01, 0x00, // Compression Code (Linear PCM)
		0x01, 0x00, // Number of channels (Monoral)
		0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
		0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
		0x01, 0x00, // Block align (8bit/Monoral)
		0x08, 0x00, // Significant bits per sample (8bit)
	}
}

func subChunkOf(id string, payload []byte) riffbin.Chunk {
	var chunkID [4]byte
	copy(chunkID[:], id)
	return &riffbin.OnMemorySubChunk{ID: chunkID, Payload: payload}
}

func waveRIFFOf(chunks ...riffbin.Chunk) *riffbin.RIFFChunk {
	return &riffbin.RIFFChunk{
		FormType: [4]byte{'W', 'A', 'V', 'E'},
		Payload:  chunks,
	}
}

func TestParseWaveRIFFSpecValidation(t *testing.T) {
	for _, tt := range []struct {
		name      string
		riffChunk *riffbin.RIFFChunk
		errIs     error
	}{
		{
			name: "DuplicateFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrDuplicateChunk,
		},
		{
			name: "DuplicateDataChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
				subChunkOf("data", []byte{0x7F}),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrDuplicateChunk,
		},
		{
			name: "DuplicateFactChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
				subChunkOf("fact", []byte{0x01, 0x00, 0x00, 0x00}),
				subChunkOf("fact", []byte{0x01, 0x00, 0x00, 0x00}),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrDuplicateChunk,
		},
		{
			name: "DuplicateInfoChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
				&riffbin.ListChunk{
					ListType: [4]byte{'I', 'N', 'F', 'O'},
					Payload:  []riffbin.Chunk{subChunkOf("IART", []byte("AAA\x00"))},
				},
				&riffbin.ListChunk{
					ListType: [4]byte{'I', 'N', 'F', 'O'},
					Payload:  []riffbin.Chunk{subChunkOf("IART", []byte("BBB\x00"))},
				},
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrDuplicateChunk,
		},
		{
			name: "DataBeforeFormat",
			riffChunk: waveRIFFOf(
				subChunkOf("data", []byte{0x7F}),
				subChunkOf("fmt ", pcm8MonoralFmtPayload()),
			),
			errIs: wavebin.ErrUnexpectedChunkOrder,
		},
		{
			name: "TooSmallFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()[:13]),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrUnexpectedChunkSize,
		},
		{
			name: "FifteenByteFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", pcm8MonoralFmtPayload()[:15]),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrUnexpectedChunkSize,
		},
		{
			name: "ZeroChannelsFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", []byte{
					0x01, 0x00, // Compression Code (Linear PCM)
					0x00, 0x00, // Number of channels (invalid)
					0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
					0x44, 0xAC, 0x00, 0x00, // Average bytes per second
					0x01, 0x00, // Block align
					0x08, 0x00, // Significant bits per sample (8bit)
				}),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrUnexpectedChannels,
		},
		{
			// regression test: this used to panic with an integer divide by zero
			name: "ZeroChannelsBasicFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", []byte{
					0x01, 0x00, // Compression Code (Linear PCM)
					0x00, 0x00, // Number of channels (invalid)
					0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
					0x44, 0xAC, 0x00, 0x00, // Average bytes per second
					0x01, 0x00, // Block align
				}),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: wavebin.ErrUnexpectedChannels,
		},
		{
			name: "PCMBlockAlignMismatch",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", []byte{
					0x01, 0x00, // Compression Code (Linear PCM)
					0x02, 0x00, // Number of channels (Stereo)
					0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
					0x10, 0xB1, 0x02, 0x00, // Average bytes per second
					0x03, 0x00, // Block align (inconsistent: 16bit/Stereo should be 4)
					0x10, 0x00, // Significant bits per sample (16bit)
				}),
				subChunkOf("data", []byte{0x7F, 0x80}),
			),
			errIs: wavebin.ErrUnexpectedBlockAlign,
		},
		{
			// regression test: a truncated cbSize field used to be silently ignored
			name: "TruncatedCbSizeFormatChunk",
			riffChunk: waveRIFFOf(
				subChunkOf("fmt ", append(pcm8MonoralFmtPayload(), 0x00)),
				subChunkOf("data", []byte{0x7F}),
			),
			errIs: io.ErrUnexpectedEOF,
		},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, _, err := wavebin.ParseWaveRIFF(tt.riffChunk, false)
			if !errors.Is(err, tt.errIs) {
				t.Errorf("err should be %v but got: %v", tt.errIs, err)
			}
		})
	}
}

func TestParseWaveRIFFSpecLeniency(t *testing.T) {
	t.Run("JunkChunksSkipped", func(t *testing.T) {
		riffChunk := waveRIFFOf(
			subChunkOf("JUNK", []byte{0x00, 0x00, 0x00, 0x00}),
			subChunkOf("fmt ", pcm8MonoralFmtPayload()),
			subChunkOf("junk", []byte{0x00, 0x00}),
			subChunkOf("data", []byte{0x7F}),
		)

		fmtChunk, _, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if fmtChunk == nil {
			t.Fatal("fmtChunk should not be nil")
		}
	})
	t.Run("FactChunkWithExtension", func(t *testing.T) {
		riffChunk := waveRIFFOf(
			subChunkOf("fmt ", pcm8MonoralFmtPayload()),
			subChunkOf("fact", []byte{0xD0, 0x07, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF}),
			subChunkOf("data", []byte{0x7F}),
		)

		_, _, factChunk, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if factChunk == nil {
			t.Fatal("factChunk should not be nil")
		}
		if factChunk.SampleLength != 2000 {
			t.Errorf("SampleLength should be 2000 but got: %d", factChunk.SampleLength)
		}
	})
	t.Run("InfoValueTrailingNulStripped", func(t *testing.T) {
		riffChunk := waveRIFFOf(
			subChunkOf("fmt ", pcm8MonoralFmtPayload()),
			&riffbin.ListChunk{
				ListType: [4]byte{'I', 'N', 'F', 'O'},
				Payload: []riffbin.Chunk{
					subChunkOf("IART", []byte("AAA\x00")),
					subChunkOf("ICMT", []byte("AA\x00\x00")),
				},
			},
			subChunkOf("data", []byte{0x7F}),
		)

		_, infoChunk, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if infoChunk == nil {
			t.Fatal("infoChunk should not be nil")
		}
		if got := infoChunk.Data[wavebin.InfoArtistIART]; got != "AAA" {
			t.Errorf("IART should be %q but got: %q", "AAA", got)
		}
		if got := infoChunk.Data[wavebin.InfoCommentICMT]; got != "AA" {
			t.Errorf("ICMT should be %q but got: %q", "AA", got)
		}
	})
	t.Run("BasicFormatChunk", func(t *testing.T) {
		riffChunk := waveRIFFOf(
			subChunkOf("fmt ", []byte{
				0x01, 0x00, // Compression Code (Linear PCM)
				0x02, 0x00, // Number of channels (Stereo)
				0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
				0x10, 0xB1, 0x02, 0x00, // Average bytes per second (44.1Hz/Stereo/16bit)
				0x04, 0x00, // Block align (16bit/Stereo)
			}),
			subChunkOf("data", []byte{0x7F, 0x80, 0x7F, 0x80}),
		)

		fmtChunk, _, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := fmtChunk.(*wavebin.BasicFormatChunk); !ok {
			t.Errorf("fmtChunk should be *wavebin.BasicFormatChunk but got: %T", fmtChunk)
		}
		if fmtChunk.SignificantBitsPerSample() != 16 {
			t.Errorf("SignificantBitsPerSample should be 16 but got: %d", fmtChunk.SignificantBitsPerSample())
		}
	})
	t.Run("IEEEFloatFormatChunk", func(t *testing.T) {
		payload := []byte{
			0x03, 0x00, // Compression Code (IEEE float)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x10, 0xB1, 0x02, 0x00, // Average bytes per second (44.1Hz/Monoral/32bit)
			0x04, 0x00, // Block align (32bit/Monoral)
			0x20, 0x00, // Significant bits per sample (32bit)
			0x00, 0x00, // Extra field size
		}
		riffChunk := waveRIFFOf(
			subChunkOf("fmt ", payload),
			subChunkOf("fact", []byte{0x01, 0x00, 0x00, 0x00}),
			subChunkOf("data", []byte{0x00, 0x00, 0x80, 0x3F}),
		)

		fmtChunk, _, factChunk, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if factChunk == nil {
			t.Fatal("factChunk should not be nil")
		}
		if !bytes.Equal(fmtChunk.Bytes(), payload) {
			t.Errorf("fmt chunk should round-trip: %v", fmtChunk.Bytes())
		}
	})
	t.Run("ExtensibleFormatChunk", func(t *testing.T) {
		payload := []byte{
			0xFE, 0xFF, // Compression Code (Extensible)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
			0x01, 0x00, // Block align (8bit/Monoral)
			0x08, 0x00, // Significant bits per sample (8bit)
			0x16, 0x00, // Extra field size (22)
			0x08, 0x00, // ValidBitsPerSample
			0x04, 0x00, 0x00, 0x00, // ChannelMask (FrontCenter)
			0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, // SubFormat (PCM)
			0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71,
		}
		riffChunk := waveRIFFOf(
			subChunkOf("fmt ", payload),
			subChunkOf("data", []byte{0x7F}),
		)

		fmtChunk, _, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(fmtChunk.ExtraField()) != 22 {
			t.Errorf("ExtraField should be 22 bytes but got: %d", len(fmtChunk.ExtraField()))
		}
		if !bytes.Equal(fmtChunk.Bytes(), payload) {
			t.Errorf("fmt chunk should round-trip: %v", fmtChunk.Bytes())
		}
	})
}
