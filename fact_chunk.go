package wavebin

import (
	"encoding/binary"
	"io"

	"github.com/karupanerura/riffbin"
)

// SampleLength is the number of sample frames per channel in the data chunk.
type SampleLength uint32

// FactChunk represents the WAVE fact chunk.
//
// The WAVE specification requires a fact chunk for every format other than
// WAVE_FORMAT_PCM. wavebin does not emit it automatically: pass a *FactChunk
// via the extras argument of CreateCompletedRIFF, CreateIncompleteRIFF or
// CreateSampleWriter when writing non-PCM data.
type FactChunk struct {
	SampleLength
}

func (f *FactChunk) Chunk() riffbin.Chunk {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, uint32(f.SampleLength))
	return &riffbin.OnMemorySubChunk{
		ID:      factBytes,
		Payload: b,
	}
}

func (f *FactChunk) ReadFrom(r io.Reader) (int64, error) {
	var b [4]byte

	n, err := io.ReadFull(r, b[:])
	if err != nil {
		return int64(n), err
	}

	f.SampleLength = SampleLength(binary.LittleEndian.Uint32(b[:]))
	return 4, nil
}
