package wavebin_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/karupanerura/riffbin"
	"github.com/karupanerura/wavebin"
)

// pcmFormatBytes builds a PCMWAVEFORMAT body. Every field is explicit so a test can
// make one of them inconsistent with the others.
func pcmFormatBytes(compressionCode, channels uint16, samplesPerSecond, averageBytesPerSecond uint32, blockAlign, bitsPerSample uint16) []byte {
	b := make([]byte, 16)
	binary.LittleEndian.PutUint16(b[0:2], compressionCode)
	binary.LittleEndian.PutUint16(b[2:4], channels)
	binary.LittleEndian.PutUint32(b[4:8], samplesPerSecond)
	binary.LittleEndian.PutUint32(b[8:12], averageBytesPerSecond)
	binary.LittleEndian.PutUint16(b[12:14], blockAlign)
	binary.LittleEndian.PutUint16(b[14:16], bitsPerSample)
	return b
}

// 8-bit monoral at 44.1kHz: block align 1, 44100 bytes per second
func validPCMFormatBytes() []byte {
	return pcmFormatBytes(0x0001, 1, 44100, 44100, 1, 8)
}

func fmtChunk(payload []byte) riffbin.Chunk {
	return &riffbin.OnMemorySubChunk{ID: riffbin.MustFourCC("fmt"), Payload: payload}
}

func dataChunk(payload []byte) riffbin.Chunk {
	return &riffbin.OnMemorySubChunk{ID: riffbin.MustFourCC("data"), Payload: payload}
}

func waveRIFF(payload ...riffbin.Chunk) *riffbin.RIFFChunk {
	return &riffbin.RIFFChunk{FormType: riffbin.MustFourCC("WAVE"), Payload: payload}
}

func TestParseWaveRIFFRejectsSpecViolations(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		riffChunk *riffbin.RIFFChunk
		expected  error
	}{
		{
			// the specification requires the format chunk to precede the sample data
			name:      "DataBeforeFormat",
			riffChunk: waveRIFF(dataChunk([]byte{0x00, 0x01}), fmtChunk(validPCMFormatBytes())),
			expected:  wavebin.ErrLackOfRequiredChunks,
		},
		{
			name:      "DuplicatedFormatChunk",
			riffChunk: waveRIFF(fmtChunk(validPCMFormatBytes()), fmtChunk(validPCMFormatBytes()), dataChunk([]byte{0x00})),
			expected:  wavebin.ErrDuplicatedChunk,
		},
		{
			name:      "DuplicatedDataChunk",
			riffChunk: waveRIFF(fmtChunk(validPCMFormatBytes()), dataChunk([]byte{0x00}), dataChunk([]byte{0x00})),
			expected:  wavebin.ErrDuplicatedChunk,
		},
		{
			// 2 channels of 8 bits need a block align of 2, not 1
			name:      "BlockAlignDoesNotMatchFormat",
			riffChunk: waveRIFF(fmtChunk(pcmFormatBytes(0x0001, 2, 44100, 44100, 1, 8)), dataChunk([]byte{0x00})),
			expected:  wavebin.ErrUnexpectedBlockAlign,
		},
		{
			name:      "ZeroBlockAlign",
			riffChunk: waveRIFF(fmtChunk(pcmFormatBytes(0x0001, 1, 44100, 44100, 0, 8)), dataChunk([]byte{0x00})),
			expected:  wavebin.ErrUnexpectedBlockAlign,
		},
		{
			// 44100 samples per second of 2 bytes is 88200 bytes per second, not 44100
			name:      "AverageBytesPerSecondDoesNotMatchFormat",
			riffChunk: waveRIFF(fmtChunk(pcmFormatBytes(0x0001, 1, 44100, 44100, 2, 16)), dataChunk([]byte{0x00, 0x01})),
			expected:  wavebin.ErrUnexpectedChunkSize,
		},
		{
			// three bytes cannot hold whole frames of two bytes
			name:      "SampleDataIsNotWholeFrames",
			riffChunk: waveRIFF(fmtChunk(pcmFormatBytes(0x0001, 1, 44100, 88200, 2, 16)), dataChunk([]byte{0x00, 0x01, 0x02})),
			expected:  wavebin.ErrUnexpectedChunkSize,
		},
		{
			// the fact chunk is required for every format other than uncompressed PCM
			name:      "NonPCMWithoutFactChunk",
			riffChunk: waveRIFF(fmtChunk(pcmFormatBytes(0x0003, 1, 44100, 176400, 4, 32)), dataChunk([]byte{0x00, 0x01, 0x02, 0x03})),
			expected:  wavebin.ErrLackOfRequiredChunks,
		},
		{
			name:      "TooShortFormatChunk",
			riffChunk: waveRIFF(fmtChunk([]byte{0x01, 0x00}), dataChunk([]byte{0x00})),
			expected:  wavebin.ErrUnexpectedChunkSize,
		},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, _, _, _, err := wavebin.ParseWaveRIFF(tt.riffChunk, false)
			if !errors.Is(err, tt.expected) {
				t.Errorf("should be %v but got: %v", tt.expected, err)
			}
		})
	}
}

// A WAVEFORMAT body declaring no channels used to divide by zero.
func TestParseWaveRIFFZeroChannels(t *testing.T) {
	t.Parallel()

	body := make([]byte, 14)
	binary.LittleEndian.PutUint16(body[0:2], 0x0001)
	binary.LittleEndian.PutUint16(body[2:4], 0) // no channels
	binary.LittleEndian.PutUint16(body[12:14], 4)

	_, _, _, _, err := wavebin.ParseWaveRIFF(waveRIFF(fmtChunk(body), dataChunk([]byte{0x00})), false)
	if err == nil {
		t.Fatal("a format chunk with no channels should be rejected")
	}
}

// JUNK and "PAD " reserve space and carry no information, so they are skipped even
// when unknown chunks are an error.
func TestParseWaveRIFFSkipsPaddingChunks(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"JUNK", "junk", "PAD "} {
		id := id
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			riffChunk := waveRIFF(
				&riffbin.OnMemorySubChunk{ID: riffbin.MustFourCC(id), Payload: []byte{0xDE, 0xAD}},
				fmtChunk(validPCMFormatBytes()),
				dataChunk([]byte{0x00, 0x01}),
			)

			if _, _, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false); err != nil {
				t.Errorf("%s should be skipped but got: %v", id, err)
			}
		})
	}
}

// INFO values are NUL-terminated strings on disk and plain strings in Go.
func TestInfoChunkZSTRRoundTrip(t *testing.T) {
	t.Parallel()

	info := &wavebin.InfoChunk{Data: map[wavebin.InfoKey]string{
		wavebin.InfoArtistIART: "karupanerura",
		wavebin.InfoTitleINAM:  "odd len",
	}}

	listChunk, ok := info.Chunk().(*riffbin.ListChunk)
	if !ok {
		t.Fatalf("should be a *riffbin.ListChunk but got: %T", info.Chunk())
	}

	for _, chunk := range listChunk.Payload {
		subChunk := chunk.(riffbin.SubChunk)
		body, err := io.ReadAll(subChunk.Body())
		if err != nil {
			t.Fatal(err)
		}
		if body[len(body)-1] != 0x00 {
			t.Errorf("%s should be NUL-terminated but got: %q", subChunk.ChunkID(), body)
		}
	}

	riffChunk := waveRIFF(fmtChunk(validPCMFormatBytes()), listChunk, dataChunk([]byte{0x00, 0x01}))

	var buf bytes.Buffer
	if _, err := riffbin.NewCompletedChunkWriter(&buf).WriteChunk(riffChunk); err != nil {
		t.Fatal(err)
	}

	parsed, err := riffbin.ReadFull(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	_, gotInfo, _, _, err := wavebin.ParseWaveRIFF(parsed, false)
	if err != nil {
		t.Fatal(err)
	}
	if df := cmp.Diff(info.Data, gotInfo.Data); df != "" {
		t.Errorf("diff = %s", df)
	}
}

// Map iteration order is random, so the emitted chunk order must be sorted to keep
// the same INFO chunk producing the same bytes.
func TestInfoChunkIsReproducible(t *testing.T) {
	t.Parallel()

	info := &wavebin.InfoChunk{Data: map[wavebin.InfoKey]string{
		wavebin.InfoArtistIART:    "a",
		wavebin.InfoTitleINAM:     "b",
		wavebin.InfoCommentICMT:   "c",
		wavebin.InfoSoftwareISFT:  "d",
		wavebin.InfoCopyrightICOP: "e",
	}}

	var first bytes.Buffer
	if _, err := riffbin.NewCompletedChunkWriter(&first).WriteChunk(waveRIFF(info.Chunk())); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		var out bytes.Buffer
		if _, err := riffbin.NewCompletedChunkWriter(&out).WriteChunk(waveRIFF(info.Chunk())); err != nil {
			t.Fatal(err)
		}
		if df := cmp.Diff(first.Bytes(), out.Bytes()); df != "" {
			t.Fatalf("run %d differs: %s", i, df)
		}
	}
}

// WAVEFORMATEX requires cbSize for every format other than uncompressed PCM.
func TestExtendedFormatChunkWritesCbSize(t *testing.T) {
	t.Parallel()

	t.Run("PCMOmitsCbSize", func(t *testing.T) {
		t.Parallel()
		f := &wavebin.ExtendedFormatChunk{MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8)}
		if got := len(f.Bytes()); got != 16 {
			t.Errorf("PCMWAVEFORMAT should be 16 bytes but got: %d", got)
		}
	})

	t.Run("IEEEFloatWritesCbSize", func(t *testing.T) {
		t.Parallel()
		f := &wavebin.ExtendedFormatChunk{MetaFormat: wavebin.NewIEEEFloatMetaFormat(wavebin.MonoralChannels, 44100, 32)}
		b := f.Bytes()
		if len(b) != 18 {
			t.Fatalf("WAVEFORMATEX should be 18 bytes but got: %d", len(b))
		}
		if cbSize := binary.LittleEndian.Uint16(b[16:18]); cbSize != 0 {
			t.Errorf("cbSize should be 0 but got: %d", cbSize)
		}
	})

	t.Run("ExtensibleWritesExtension", func(t *testing.T) {
		t.Parallel()
		f := &wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewExtensibleMetaFormat(wavebin.StereoChannels, 44100, 16, 16, wavebin.ChannelMaskFrontLeft|wavebin.ChannelMaskFrontRight, [16]byte{}),
		}
		b := f.Bytes()
		if len(b) != 40 {
			t.Fatalf("WAVEFORMATEXTENSIBLE should be 40 bytes but got: %d", len(b))
		}
		if cbSize := binary.LittleEndian.Uint16(b[16:18]); cbSize != 22 {
			t.Errorf("cbSize should be 22 but got: %d", cbSize)
		}
	})
}

// A truncated cbSize used to be reported as a successful read.
func TestExtendedFormatChunkReportsTruncation(t *testing.T) {
	t.Parallel()

	body := append(validPCMFormatBytes(), 0x16) // one byte of a two byte cbSize

	f := &wavebin.ExtendedFormatChunk{}
	if _, err := f.ReadFrom(bytes.NewReader(body)); err == nil {
		t.Error("a truncated cbSize should be reported")
	}
}
