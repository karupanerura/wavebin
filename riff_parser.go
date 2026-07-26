package wavebin

import (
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
	ErrUnexpectedBlockAlign = errors.New("unexpected block align")
	ErrUnknownChunk         = errors.New("unknown chunk")
	ErrUnknownListType      = errors.New("unknown list type")
	ErrLackOfRequiredChunks = errors.New("lack of required chunks")
	ErrDuplicatedChunk      = errors.New("duplicated chunk")
)

func ParseWaveRIFF(riffChunk *riffbin.RIFFChunk, ignoreUnknownChunk bool) (fmtChunk FormatChunk, infoChunk *InfoChunk, factChunk *FactChunk, sampleReader riffbin.SubChunk, err error) {
	if riffChunk.FormType != waveBytes {
		err = fmt.Errorf("%w: %s", ErrUnexpectedFormType, riffChunk.FormType)
		return
	}

	for _, chunk := range riffChunk.Payload {
		id := chunk.ChunkID()
		if isPaddingChunk(id) {
			continue
		}

		switch id {
		case fmtBytes:
			if fmtChunk != nil {
				err = fmt.Errorf("RIFF[WAVE].fmt: %w", ErrDuplicatedChunk)
				return
			}

			fmtChunk, err = parseFormatChunk(chunk)
			if err != nil {
				return
			}
		case dataBytes:
			if sampleReader != nil {
				err = fmt.Errorf("RIFF[WAVE].data: %w", ErrDuplicatedChunk)
				return
			}
			if fmtChunk == nil {
				// the specification requires the format chunk to precede the sample data
				err = fmt.Errorf("RIFF[WAVE].data: %w", ErrLackOfRequiredChunks)
				return
			}

			sampleReader, err = parseDataChunk(chunk)
			if err != nil {
				return
			}
		case listBytes:
			listChunk, ok := chunk.(*riffbin.ListChunk)
			if !ok {
				err = fmt.Errorf("RIFF[WAVE].LIST: %w", ErrUnexpectedChunkType)
				return
			}

			if listChunk.ListType == infoBytes {
				if infoChunk != nil {
					err = fmt.Errorf("RIFF[WAVE].INFO: %w", ErrDuplicatedChunk)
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

				err = fmt.Errorf("RIFF[WAVE].LIST[%s]: %w", listChunk.ListType, ErrUnknownListType)
				return
			}
		case factBytes:
			if factChunk != nil {
				err = fmt.Errorf("RIFF[WAVE].fact: %w", ErrDuplicatedChunk)
				return
			}

			factChunk, err = parseFactChunk(chunk)
			if err != nil {
				return
			}
		default:
			// unknown chunk
			if ignoreUnknownChunk {
				continue
			}

			err = fmt.Errorf("RIFF[WAVE].%s: %w", id, ErrUnknownChunk)
			return
		}
	}
	if fmtChunk == nil || sampleReader == nil {
		err = ErrLackOfRequiredChunks
		return
	}

	// the fact chunk is required for every format other than uncompressed PCM
	if factChunk == nil && fmtChunk.CompressionCode() != uint16(pcmCompressionCode) {
		err = fmt.Errorf("RIFF[WAVE].fact: %w", ErrLackOfRequiredChunks)
		return
	}

	if err = validateFormatChunk(fmtChunk); err != nil {
		return
	}

	// the sample data must hold whole sample frames
	if blockAlign := int64(fmtChunk.BlockAlign()); blockAlign != 0 && sampleReader.BodySize()%blockAlign != 0 {
		err = fmt.Errorf("RIFF[WAVE].data: %w: %d bytes is not a multiple of the %d byte block align", ErrUnexpectedChunkSize, sampleReader.BodySize(), blockAlign)
		return
	}

	return
}

// validateFormatChunk checks the fields of the format chunk against each other.
// A mismatch means the file cannot be decoded as it describes itself.
func validateFormatChunk(fmtChunk FormatChunk) error {
	channels := fmtChunk.Channels()
	if channels == 0 {
		return fmt.Errorf("RIFF[WAVE].fmt: %w: zero channels", ErrUnexpectedChunkSize)
	}

	blockAlign := fmtChunk.BlockAlign()
	if blockAlign == 0 {
		return fmt.Errorf("RIFF[WAVE].fmt: %w: zero block align", ErrUnexpectedBlockAlign)
	}

	// only uncompressed formats have a block align derivable from the sample width
	switch CompressionCode(fmtChunk.CompressionCode()) {
	case pcmCompressionCode, ieeeFloatCompressionCode:
		bits := fmtChunk.SignificantBitsPerSample()
		if want := channels * ((bits + 7) / 8); blockAlign != want {
			return fmt.Errorf("RIFF[WAVE].fmt: %w: block align is %d but %d channels of %d bits need %d", ErrUnexpectedBlockAlign, blockAlign, channels, bits, want)
		}
	}

	if want := fmtChunk.SamplesPerSecond() * uint32(blockAlign); fmtChunk.AverageBytesPerSecond() != want {
		return fmt.Errorf("RIFF[WAVE].fmt: %w: average bytes per second is %d but %d samples per second of %d bytes need %d", ErrUnexpectedChunkSize, fmtChunk.AverageBytesPerSecond(), fmtChunk.SamplesPerSecond(), blockAlign, want)
	}

	return nil
}

func parseFormatChunk(chunk riffbin.Chunk) (FormatChunk, error) {
	subChunk, ok := chunk.(riffbin.SubChunk)
	if !ok {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", ErrUnexpectedChunkType)
	}

	// WAVEFORMAT is 14 bytes; PCMWAVEFORMAT adds the sample width, WAVEFORMATEX adds
	// cbSize on top of that, and WAVEFORMATEXTENSIBLE adds 22 more bytes of extension.
	if subChunk.BodySize() < 14 {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w: %d bytes", ErrUnexpectedChunkSize, subChunk.BodySize())
	}

	if subChunk.BodySize() == 14 {
		fmtChunk := &BasicFormatChunk{}
		_, err := fmtChunk.ReadFrom(subChunk.Body())
		if err != nil {
			return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", err)
		}

		return fmtChunk, nil
	}

	fmtChunk := &ExtendedFormatChunk{}
	_, err := fmtChunk.ReadFrom(subChunk.Body())
	if err != nil {
		return nil, fmt.Errorf("RIFF[WAVE].fmt: %w", err)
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
	if subChunk.BodySize() != 4 {
		return nil, fmt.Errorf("RIFF[WAVE].fact: %w", ErrUnexpectedChunkSize)
	}

	var b [4]byte
	_, err := io.ReadFull(subChunk.Body(), b[:])
	if err != nil {
		return nil, fmt.Errorf("RIFF[WAVE].fact: %w", err)
	}

	return &FactChunk{SampleLength: SampleLength(binary.LittleEndian.Uint32(b[:]))}, nil
}

func parseInfoChunk(listChunk *riffbin.ListChunk) (*InfoChunk, error) {
	infoChunk := &InfoChunk{Data: map[InfoKey]string{}}
	for _, chunk := range listChunk.Payload {
		id := chunk.ChunkID()
		subChunk, ok := chunk.(riffbin.SubChunk)
		if !ok {
			return nil, fmt.Errorf("RIFF[WAVE].INFO.%s: %w", id, ErrUnexpectedChunkType)
		}

		var s strings.Builder
		_, err := io.Copy(&s, subChunk.Body())
		if err != nil {
			return nil, fmt.Errorf("RIFF[WAVE].INFO.%s: %w", id, err)
		}

		// INFO values are NUL-terminated strings (ZSTR)
		infoChunk.Data[InfoKey(id)] = strings.TrimRight(s.String(), "\x00")
	}

	return infoChunk, nil
}
