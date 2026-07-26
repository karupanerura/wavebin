package wavebin

import (
	"io"

	"github.com/karupanerura/riffbin"
)

var (
	waveBytes = riffbin.MustFourCC("WAVE")
	listBytes = riffbin.MustFourCC("LIST")
	fmtBytes  = riffbin.MustFourCC("fmt")
	factBytes = riffbin.MustFourCC("fact")
	infoBytes = riffbin.MustFourCC("INFO")
	dataBytes = riffbin.MustFourCC("data")

	// Chunks reserved for alignment and padding. The RIFF specification spells them
	// JUNK and "PAD "; the lowercase spelling is accepted because it occurs in the wild.
	junkBytes      = riffbin.MustFourCC("JUNK")
	lowerJunkBytes = riffbin.MustFourCC("junk")
	padBytes       = riffbin.MustFourCC("PAD")
)

// isPaddingChunk reports whether id names a chunk that carries no information and
// exists only to align or reserve space.
func isPaddingChunk(id riffbin.FourCC) bool {
	return id == junkBytes || id == lowerJunkBytes || id == padBytes
}

type ChunkProvider interface {
	Chunk() riffbin.Chunk
}

func CreateCompletedRIFF(format FormatChunk, samples []byte, extras ...ChunkProvider) *riffbin.RIFFChunk {
	return createRIFF(format, &riffbin.OnMemorySubChunk{
		ID:      dataBytes,
		Payload: samples,
	}, extras...)
}

func CreateIncompleteRIFF(format FormatChunk, r io.Reader, extras ...ChunkProvider) *riffbin.RIFFChunk {
	dataChunk := riffbin.NewIncompleteSubChunk(dataBytes, r)
	return createRIFF(format, dataChunk, extras...)
}

func createRIFF(format FormatChunk, dataChunk riffbin.Chunk, extras ...ChunkProvider) *riffbin.RIFFChunk {
	chunks := make([]riffbin.Chunk, 2+len(extras))
	chunks[0] = format.Chunk()
	for i, extra := range extras {
		chunks[i+1] = extra.Chunk()
	}
	chunks[len(chunks)-1] = dataChunk
	return &riffbin.RIFFChunk{
		FormType: waveBytes,
		Payload:  chunks,
	}
}
