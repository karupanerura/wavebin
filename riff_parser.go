package wavebin

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/karupanerura/riffbin"
)

var (
	ErrUnexpectedFormType   = errors.New("unexpected form type")
	ErrUnexpectedChunkType  = errors.New("unexpected chunk type")
	ErrUnexpectedChunkSize  = errors.New("unexpected chunk size")
	ErrUnexpectedChunkOrder = errors.New("unexpected chunk order")
	ErrUnexpectedBlockAlign = errors.New("unexpected block align")
	ErrUnexpectedChannels   = errors.New("unexpected number of channels")
	ErrDuplicateChunk       = errors.New("duplicate chunk")
	ErrUnknownChunk         = errors.New("unknown chunk")
	ErrUnknownListType      = errors.New("unknown list type")
	ErrLackOfRequiredChunks = errors.New("lack of required chunks")
)

// ParseWaveRIFF parses a RIFF chunk as the WAVE format.
//
// The fmt and data chunks are required and the fmt chunk must precede the data chunk.
// Duplicates of the fmt, data, fact and LIST INFO chunks are rejected with ErrDuplicateChunk
// even when ignoreUnknownChunk is true, because they are structural errors.
// JUNK chunks are always skipped. Other chunks are skipped when ignoreUnknownChunk is true,
// or rejected with ErrUnknownChunk (or ErrUnknownListType) otherwise.
func ParseWaveRIFF(riffChunk *riffbin.RIFFChunk, ignoreUnknownChunk bool) (fmtChunk FormatChunk, infoChunk *InfoChunk, factChunk *FactChunk, sampleReader riffbin.SubChunk, err error) {
	if riffChunk.FormType != waveBytes {
		err = fmt.Errorf("%w: %s", ErrUnexpectedFormType, string(riffChunk.FormType[:]))
		return
	}

	fmtIndex, dataIndex := -1, -1
	for i, chunk := range riffChunk.Payload {
		if bytes.Equal(chunk.ChunkID(), junkBytes[:]) || bytes.Equal(chunk.ChunkID(), junkUpperBytes[:]) {
			continue
		}

		if bytes.Equal(chunk.ChunkID(), fmtBytes[:]) {
			if fmtChunk != nil {
				err = fmt.Errorf("RIFF[WAVE].fmt: %w", ErrDuplicateChunk)
				return
			}

			fmtIndex = i
			fmtChunk, err = parseFormatChunk(chunk)
			if err != nil {
				return
			}
		} else if bytes.Equal(chunk.ChunkID(), dataBytes[:]) {
			if sampleReader != nil {
				err = fmt.Errorf("RIFF[WAVE].data: %w", ErrDuplicateChunk)
				return
			}

			dataIndex = i
			sampleReader, err = parseDataChunk(chunk)
			if err != nil {
				return
			}
		} else if bytes.Equal(chunk.ChunkID(), listBytes[:]) {
			listChunk, ok := chunk.(*riffbin.ListChunk)
			if !ok {
				err = fmt.Errorf("RIFF[WAVE].LIST: %w", ErrUnexpectedChunkType)
				return
			}

			if listChunk.ListType == infoBytes {
				if infoChunk != nil {
					err = fmt.Errorf("RIFF[WAVE].LIST[INFO]: %w", ErrDuplicateChunk)
					return
				}

				infoChunk, err = parseInfoChunk(listChunk)
				if err != nil {
					return
				}
			} else {
				// unknown chunk
				if ignoreUnknownChunk {
					continue
				}

				err = fmt.Errorf("RIFF[WAVE].LIST[%s]: %w", string(listChunk.ListType[:]), ErrUnknownListType)
				return
			}
		} else if bytes.Equal(chunk.ChunkID(), factBytes[:]) {
			if factChunk != nil {
				err = fmt.Errorf("RIFF[WAVE].fact: %w", ErrDuplicateChunk)
				return
			}

			factChunk, err = parseFactChunk(chunk)
			if err != nil {
				return
			}
		} else {
			// unknown chunk
			if ignoreUnknownChunk {
				continue
			}

			err = fmt.Errorf("RIFF[WAVE].%s: %w", string(chunk.ChunkID()), ErrUnknownChunk)
			return
		}
	}
	if fmtChunk == nil || sampleReader == nil {
		err = ErrLackOfRequiredChunks
		return
	}
	if dataIndex < fmtIndex {
		err = fmt.Errorf("RIFF[WAVE].data: fmt chunk must precede data chunk: %w", ErrUnexpectedChunkOrder)
		return
	}

	return
}

func parseFormatChunk(chunk riffbin.Chunk) (FormatChunk, error) {
	subChunk, ok := chunk.(riffbin.SubChunk)
	if !ok {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", ErrUnexpectedChunkType)
	}

	// 14 bytes is the legacy WAVEFORMAT layout, 16 bytes or more is WAVEFORMATEX.
	bodySize := subChunk.BodySize()
	if bodySize < 14 || bodySize == 15 {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w: %d", ErrUnexpectedChunkSize, bodySize)
	}

	var fmtChunk FormatChunk
	if bodySize == 14 {
		basicFormatChunk := &BasicFormatChunk{}
		if _, err := basicFormatChunk.ReadFrom(subChunk); err != nil {
			return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", err)
		}

		fmtChunk = basicFormatChunk
	} else {
		extendedFormatChunk := &ExtendedFormatChunk{}
		if _, err := extendedFormatChunk.ReadFrom(subChunk); err != nil {
			return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", err)
		}

		fmtChunk = extendedFormatChunk
	}

	if fmtChunk.Channels() == 0 {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w: 0", ErrUnexpectedChannels)
	}
	if fmtChunk.CompressionCode() == uint16(PCMCompressionCode) {
		expectedBlockAlign := uint32(fmtChunk.Channels()) * ((uint32(fmtChunk.SignificantBitsPerSample()) + 7) / 8)
		if uint32(fmtChunk.BlockAlign()) != expectedBlockAlign {
			return nil, fmt.Errorf("RIFF[WAVE].fmt: %w: %d", ErrUnexpectedBlockAlign, fmtChunk.BlockAlign())
		}
	}

	return fmtChunk, nil
}

func parseDataChunk(chunk riffbin.Chunk) (riffbin.SubChunk, error) {
	subChunk, ok := chunk.(riffbin.SubChunk)
	if !ok {
		return nil, fmt.Errorf("RIFF[WAVE].data: %w", ErrUnexpectedChunkType)
	}

	return subChunk, nil
}

func parseFactChunk(chunk riffbin.Chunk) (*FactChunk, error) {
	subChunk, ok := chunk.(riffbin.SubChunk)
	if !ok {
		return nil, fmt.Errorf("RIFF[WAVE].fact: %w", ErrUnexpectedChunkType)
	}
	// The fact chunk may be extended with additional fields in the future,
	// so accept any size that can hold the sample length.
	if subChunk.BodySize() < 4 {
		return nil, fmt.Errorf("RIFF[WAVE].fact: %w", ErrUnexpectedChunkSize)
	}

	var b [4]byte
	_, err := io.ReadFull(subChunk, b[:])
	if err != nil {
		return nil, fmt.Errorf("RIFF[WAVE].fact: %w", err)
	}

	return &FactChunk{SampleLength: SampleLength(binary.LittleEndian.Uint32(b[:]))}, nil
}

func parseInfoChunk(listChunk *riffbin.ListChunk) (*InfoChunk, error) {
	infoChunk := &InfoChunk{Data: map[InfoKey]string{}}
	for _, chunk := range listChunk.Payload {
		subChunk, ok := chunk.(riffbin.SubChunk)
		if !ok {
			return nil, fmt.Errorf("RIFF[WAVE].INFO.%s: %w", string(chunk.ChunkID()), ErrUnexpectedChunkType)
		}

		var s strings.Builder
		_, err := io.Copy(&s, subChunk)
		if err != nil {
			return nil, fmt.Errorf("RIFF[WAVE].INFO.%s: %w", string(chunk.ChunkID()), err)
		}

		var key InfoKey
		copy(key[:], subChunk.ChunkID())
		// INFO values are ZSTR: strip the NUL terminator and any alignment padding.
		infoChunk.Data[key] = strings.TrimRight(s.String(), "\x00")
	}

	return infoChunk, nil
}
