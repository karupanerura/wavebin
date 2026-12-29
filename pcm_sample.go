package wavebin

import (
	"encoding/binary"
	"io"
	"math"
)

type PCMSample interface {
	// PutSamples encodes one frame into exactly ByteSize() bytes.
	PutSamples([]byte)
	// ByteSize is the WAVE block alignment in bytes (1 through 65535).
	ByteSize() int
}

type PCMSampleParser[T PCMSample] interface {
	ParseFromReader(r io.Reader) (T, error)
}

type PCM8BitMonoralSample uint8

func (s PCM8BitMonoralSample) PutSamples(p []byte) {
	p[0] = uint8(s)
}

func (s PCM8BitMonoralSample) ByteSize() int {
	return 1
}

type PCM8BitMonoralSampleParser struct{}

var _ PCMSampleParser[PCM8BitMonoralSample] = PCM8BitMonoralSampleParser{}

func (PCM8BitMonoralSampleParser) ParseFromReader(r io.Reader) (PCM8BitMonoralSample, error) {
	var b [1]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return 0, err
	}

	return PCM8BitMonoralSample(b[0]), nil
}

type PCM8BitStereoSample struct{ L, R uint8 }

func (s PCM8BitStereoSample) PutSamples(p []byte) {
	_ = p[1] // early bounds check to guarantee safety of writes below
	p[0] = s.L
	p[1] = s.R
}

func (s PCM8BitStereoSample) ByteSize() int {
	return 2
}

type PCM8BitStereoSampleParser struct{}

var _ PCMSampleParser[PCM8BitStereoSample] = PCM8BitStereoSampleParser{}

func (PCM8BitStereoSampleParser) ParseFromReader(r io.Reader) (PCM8BitStereoSample, error) {
	var b [2]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return PCM8BitStereoSample{}, err
	}

	return PCM8BitStereoSample{L: b[0], R: b[1]}, nil
}

type PCM16BitMonoralSample int16

func (s PCM16BitMonoralSample) PutSamples(p []byte) {
	_ = p[1] // early bounds check to guarantee safety of writes below
	binary.LittleEndian.PutUint16(p, uint16(s))
}

func (s PCM16BitMonoralSample) ByteSize() int {
	return 2
}

type PCM16BitMonoralSampleParser struct{}

var _ PCMSampleParser[PCM16BitMonoralSample] = PCM16BitMonoralSampleParser{}

func (PCM16BitMonoralSampleParser) ParseFromReader(r io.Reader) (PCM16BitMonoralSample, error) {
	var b [2]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return 0, err
	}

	return PCM16BitMonoralSample(binary.LittleEndian.Uint16(b[:])), nil
}

type PCM16BitStereoSample struct{ L, R int16 }

func (s PCM16BitStereoSample) PutSamples(p []byte) {
	_ = p[3] // early bounds check to guarantee safety of writes below
	binary.LittleEndian.PutUint16(p[0:2], uint16(s.L))
	binary.LittleEndian.PutUint16(p[2:4], uint16(s.R))
}

func (s PCM16BitStereoSample) ByteSize() int {
	return 4
}

type PCM16BitStereoSampleParser struct{}

var _ PCMSampleParser[PCM16BitStereoSample] = PCM16BitStereoSampleParser{}

func (PCM16BitStereoSampleParser) ParseFromReader(r io.Reader) (PCM16BitStereoSample, error) {
	var b [4]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return PCM16BitStereoSample{}, err
	}

	return PCM16BitStereoSample{
		L: int16(binary.LittleEndian.Uint16(b[0:2])),
		R: int16(binary.LittleEndian.Uint16(b[2:4])),
	}, nil
}

func putInt24(p []byte, v int32) {
	_ = p[2]
	p[0] = byte(v)
	p[1] = byte(v >> 8)
	p[2] = byte(v >> 16)
}

func readInt24(p []byte) int32 {
	// Interpret the high byte as signed to extend bit 23 through the high bits.
	return int32(int8(p[2]))<<16 | int32(p[1])<<8 | int32(p[0])
}

// PCM24BitMonoralSample is a mono signed 24-bit PCM frame.
// Only the low 24 bits of each channel are written.
type PCM24BitMonoralSample int32

func (s PCM24BitMonoralSample) PutSamples(p []byte) {
	putInt24(p, int32(s))
}

func (s PCM24BitMonoralSample) ByteSize() int {
	return 3
}

// PCM24BitMonoralSampleParser reads mono signed 24-bit PCM frames.
type PCM24BitMonoralSampleParser struct{}

var _ PCMSampleParser[PCM24BitMonoralSample] = PCM24BitMonoralSampleParser{}

func (PCM24BitMonoralSampleParser) ParseFromReader(r io.Reader) (PCM24BitMonoralSample, error) {
	var b [3]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, err
	}
	return PCM24BitMonoralSample(readInt24(b[:])), nil
}

// PCM24BitStereoSample is a stereo signed 24-bit PCM frame.
// Only the low 24 bits of each channel are written.
type PCM24BitStereoSample struct{ L, R int32 }

func (s PCM24BitStereoSample) PutSamples(p []byte) {
	_ = p[5]
	putInt24(p[:3], s.L)
	putInt24(p[3:], s.R)
}

func (s PCM24BitStereoSample) ByteSize() int {
	return 6
}

// PCM24BitStereoSampleParser reads stereo signed 24-bit PCM frames.
type PCM24BitStereoSampleParser struct{}

var _ PCMSampleParser[PCM24BitStereoSample] = PCM24BitStereoSampleParser{}

func (PCM24BitStereoSampleParser) ParseFromReader(r io.Reader) (PCM24BitStereoSample, error) {
	var b [6]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return PCM24BitStereoSample{}, err
	}
	return PCM24BitStereoSample{
		L: readInt24(b[:3]),
		R: readInt24(b[3:]),
	}, nil
}

// PCM32BitMonoralSample is a mono signed 32-bit PCM frame.
type PCM32BitMonoralSample int32

func (s PCM32BitMonoralSample) PutSamples(p []byte) {
	binary.LittleEndian.PutUint32(p, uint32(s))
}

func (s PCM32BitMonoralSample) ByteSize() int {
	return 4
}

// PCM32BitMonoralSampleParser reads mono signed 32-bit PCM frames.
type PCM32BitMonoralSampleParser struct{}

var _ PCMSampleParser[PCM32BitMonoralSample] = PCM32BitMonoralSampleParser{}

func (PCM32BitMonoralSampleParser) ParseFromReader(r io.Reader) (PCM32BitMonoralSample, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, err
	}
	return PCM32BitMonoralSample(binary.LittleEndian.Uint32(b[:])), nil
}

// PCM32BitStereoSample is a stereo signed 32-bit PCM frame.
type PCM32BitStereoSample struct{ L, R int32 }

func (s PCM32BitStereoSample) PutSamples(p []byte) {
	_ = p[7]
	binary.LittleEndian.PutUint32(p[:4], uint32(s.L))
	binary.LittleEndian.PutUint32(p[4:], uint32(s.R))
}

func (s PCM32BitStereoSample) ByteSize() int {
	return 8
}

// PCM32BitStereoSampleParser reads stereo signed 32-bit PCM frames.
type PCM32BitStereoSampleParser struct{}

var _ PCMSampleParser[PCM32BitStereoSample] = PCM32BitStereoSampleParser{}

func (PCM32BitStereoSampleParser) ParseFromReader(r io.Reader) (PCM32BitStereoSample, error) {
	var b [8]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return PCM32BitStereoSample{}, err
	}
	return PCM32BitStereoSample{
		L: int32(binary.LittleEndian.Uint32(b[:4])),
		R: int32(binary.LittleEndian.Uint32(b[4:])),
	}, nil
}

// IEEEFloat32BitMonoralSample is a mono 32-bit IEEE float frame.
type IEEEFloat32BitMonoralSample float32

func (s IEEEFloat32BitMonoralSample) PutSamples(p []byte) {
	binary.LittleEndian.PutUint32(p, math.Float32bits(float32(s)))
}

func (s IEEEFloat32BitMonoralSample) ByteSize() int {
	return 4
}

// IEEEFloat32BitMonoralSampleParser reads mono 32-bit IEEE float frames.
type IEEEFloat32BitMonoralSampleParser struct{}

var _ PCMSampleParser[IEEEFloat32BitMonoralSample] = IEEEFloat32BitMonoralSampleParser{}

func (IEEEFloat32BitMonoralSampleParser) ParseFromReader(r io.Reader) (IEEEFloat32BitMonoralSample, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, err
	}
	return IEEEFloat32BitMonoralSample(math.Float32frombits(binary.LittleEndian.Uint32(b[:]))), nil
}

// IEEEFloat32BitStereoSample is a stereo 32-bit IEEE float frame.
type IEEEFloat32BitStereoSample struct{ L, R float32 }

func (s IEEEFloat32BitStereoSample) PutSamples(p []byte) {
	_ = p[7]
	binary.LittleEndian.PutUint32(p[:4], math.Float32bits(s.L))
	binary.LittleEndian.PutUint32(p[4:], math.Float32bits(s.R))
}

func (s IEEEFloat32BitStereoSample) ByteSize() int {
	return 8
}

// IEEEFloat32BitStereoSampleParser reads stereo 32-bit IEEE float frames.
type IEEEFloat32BitStereoSampleParser struct{}

var _ PCMSampleParser[IEEEFloat32BitStereoSample] = IEEEFloat32BitStereoSampleParser{}

func (IEEEFloat32BitStereoSampleParser) ParseFromReader(r io.Reader) (IEEEFloat32BitStereoSample, error) {
	var b [8]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return IEEEFloat32BitStereoSample{}, err
	}
	return IEEEFloat32BitStereoSample{
		L: math.Float32frombits(binary.LittleEndian.Uint32(b[:4])),
		R: math.Float32frombits(binary.LittleEndian.Uint32(b[4:])),
	}, nil
}
