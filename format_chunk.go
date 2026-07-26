package wavebin

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/karupanerura/riffbin"
)

type FormatChunk interface {
	ChunkProvider
	MetaFormat
	Bytes() []byte
}

type BasicFormatChunk struct {
	MetaFormat
}

func (f *BasicFormatChunk) Bytes() (b []byte) {
	b = make([]byte, 14)

	binary.LittleEndian.PutUint16(b[:2], f.CompressionCode())
	binary.LittleEndian.PutUint16(b[2:4], f.Channels())
	binary.LittleEndian.PutUint32(b[4:8], f.SamplesPerSecond())
	binary.LittleEndian.PutUint32(b[8:12], f.AverageBytesPerSecond())
	binary.LittleEndian.PutUint16(b[12:14], f.BlockAlign())

	return
}

func (f *BasicFormatChunk) ReadFrom(r io.Reader) (int64, error) {
	var b [14]byte

	n, err := io.ReadFull(r, b[:])
	if err != nil {
		return int64(n), err
	}

	mf := &rawMetaFormat{
		compressionCode:       binary.LittleEndian.Uint16(b[:2]),
		channels:              binary.LittleEndian.Uint16(b[2:4]),
		samplesPerSecond:      binary.LittleEndian.Uint32(b[4:8]),
		averageBytesPerSecond: binary.LittleEndian.Uint32(b[8:12]),
		blockAlign:            binary.LittleEndian.Uint16(b[12:14]),
	}

	// WAVEFORMAT carries no sample width, so derive it from the frame size.
	// A channel count of zero is malformed and would divide by zero here.
	if mf.channels == 0 {
		return 14, fmt.Errorf("%w: zero channels", ErrUnexpectedChunkSize)
	}
	mf.significantBitsPerSample = 8 * mf.blockAlign / mf.channels
	f.MetaFormat = mf

	return 14, nil
}

func (f *BasicFormatChunk) Chunk() riffbin.Chunk {
	return &riffbin.OnMemorySubChunk{
		ID:      fmtBytes,
		Payload: f.Bytes(),
	}
}

type ExtendedFormatChunk struct {
	MetaFormat
}

func (f *ExtendedFormatChunk) Bytes() (b []byte) {
	s := 16
	ef := f.ExtraField()
	// WAVEFORMATEX requires cbSize for every format other than uncompressed PCM,
	// even when there is no extension to describe.
	withSize := len(ef) != 0 || f.CompressionCode() != uint16(pcmCompressionCode)
	if withSize {
		s += 2 + len(ef)
	}
	b = make([]byte, s)

	binary.LittleEndian.PutUint16(b[:2], f.CompressionCode())
	binary.LittleEndian.PutUint16(b[2:4], f.Channels())
	binary.LittleEndian.PutUint32(b[4:8], f.SamplesPerSecond())
	binary.LittleEndian.PutUint32(b[8:12], f.AverageBytesPerSecond())
	binary.LittleEndian.PutUint16(b[12:14], f.BlockAlign())
	binary.LittleEndian.PutUint16(b[14:16], f.SignificantBitsPerSample())
	if withSize {
		binary.LittleEndian.PutUint16(b[16:18], uint16(len(ef)))
		copy(b[18:], ef)
	}

	return
}

func (f *ExtendedFormatChunk) ReadFrom(r io.Reader) (int64, error) {
	var b [16]byte

	n, err := io.ReadFull(r, b[:])
	if err != nil {
		return int64(n), err
	}

	mf := &rawMetaFormat{
		compressionCode:          binary.LittleEndian.Uint16(b[:2]),
		channels:                 binary.LittleEndian.Uint16(b[2:4]),
		samplesPerSecond:         binary.LittleEndian.Uint32(b[4:8]),
		averageBytesPerSecond:    binary.LittleEndian.Uint32(b[8:12]),
		blockAlign:               binary.LittleEndian.Uint16(b[12:14]),
		significantBitsPerSample: binary.LittleEndian.Uint16(b[14:16]),
	}
	f.MetaFormat = mf

	// cbSize is absent in PCMWAVEFORMAT and present from WAVEFORMATEX onwards
	n, err = io.ReadFull(r, b[:2])
	if errors.Is(err, io.EOF) {
		return int64(len(b)), nil
	} else if err != nil {
		return int64(len(b) + n), err
	}

	extraFieldSize := binary.LittleEndian.Uint16(b[:2])
	if extraFieldSize == 0 {
		return int64(len(b) + 2), nil
	}
	mf.extraField = make([]byte, extraFieldSize)
	n, err = io.ReadFull(r, mf.extraField)
	if err != nil {
		return int64(len(b) + 2 + n), err
	}

	return int64(len(b) + 2 + n), nil
}

func (f *ExtendedFormatChunk) Chunk() riffbin.Chunk {
	return &riffbin.OnMemorySubChunk{
		ID:      fmtBytes,
		Payload: f.Bytes(),
	}
}
