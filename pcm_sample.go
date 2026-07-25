package wavebin

import (
	"encoding/binary"
	"io"
	"math"
)

type PCMSample interface {
	PutSamples([]byte)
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
	binary.LittleEndian.PutUint16(p, encode16bitSignedInt(int16(s)))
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

	return PCM16BitMonoralSample(decode16bitSignedInt(binary.LittleEndian.Uint16(b[:]))), nil
}

type PCM16BitStereoSample struct{ L, R int16 }

func (s PCM16BitStereoSample) PutSamples(p []byte) {
	_ = p[3] // early bounds check to guarantee safety of writes below
	binary.LittleEndian.PutUint16(p[0:2], encode16bitSignedInt(s.L))
	binary.LittleEndian.PutUint16(p[2:4], encode16bitSignedInt(s.R))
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
		L: decode16bitSignedInt(binary.LittleEndian.Uint16(b[0:2])),
		R: decode16bitSignedInt(binary.LittleEndian.Uint16(b[2:4])),
	}, nil
}

type PCM24BitMonoralSample int32

// PutSamples writes the sample as 3 bytes of little-endian two's complement.
// Bits 24-31 of the underlying int32 are ignored.
func (s PCM24BitMonoralSample) PutSamples(p []byte) {
	_ = p[2] // early bounds check to guarantee safety of writes below
	v := uint32(int32(s))
	p[0] = byte(v)
	p[1] = byte(v >> 8)
	p[2] = byte(v >> 16)
}

func (s PCM24BitMonoralSample) ByteSize() int {
	return 3
}

type PCM24BitMonoralSampleParser struct{}

var _ PCMSampleParser[PCM24BitMonoralSample] = PCM24BitMonoralSampleParser{}

func (PCM24BitMonoralSampleParser) ParseFromReader(r io.Reader) (PCM24BitMonoralSample, error) {
	var b [3]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return 0, err
	}

	return PCM24BitMonoralSample(decode24bitSignedInt(b)), nil
}

type PCM24BitStereoSample struct{ L, R int32 }

// PutSamples writes each channel as 3 bytes of little-endian two's complement.
// Bits 24-31 of the underlying int32 values are ignored.
func (s PCM24BitStereoSample) PutSamples(p []byte) {
	_ = p[5] // early bounds check to guarantee safety of writes below
	l, r := uint32(s.L), uint32(s.R)
	p[0] = byte(l)
	p[1] = byte(l >> 8)
	p[2] = byte(l >> 16)
	p[3] = byte(r)
	p[4] = byte(r >> 8)
	p[5] = byte(r >> 16)
}

func (s PCM24BitStereoSample) ByteSize() int {
	return 6
}

type PCM24BitStereoSampleParser struct{}

var _ PCMSampleParser[PCM24BitStereoSample] = PCM24BitStereoSampleParser{}

func (PCM24BitStereoSampleParser) ParseFromReader(r io.Reader) (PCM24BitStereoSample, error) {
	var b [6]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return PCM24BitStereoSample{}, err
	}

	return PCM24BitStereoSample{
		L: decode24bitSignedInt([3]byte{b[0], b[1], b[2]}),
		R: decode24bitSignedInt([3]byte{b[3], b[4], b[5]}),
	}, nil
}

type IEEEFloat32BitMonoralSample float32

func (s IEEEFloat32BitMonoralSample) PutSamples(p []byte) {
	_ = p[3] // early bounds check to guarantee safety of writes below
	binary.LittleEndian.PutUint32(p, math.Float32bits(float32(s)))
}

func (s IEEEFloat32BitMonoralSample) ByteSize() int {
	return 4
}

type IEEEFloat32BitMonoralSampleParser struct{}

var _ PCMSampleParser[IEEEFloat32BitMonoralSample] = IEEEFloat32BitMonoralSampleParser{}

func (IEEEFloat32BitMonoralSampleParser) ParseFromReader(r io.Reader) (IEEEFloat32BitMonoralSample, error) {
	var b [4]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return 0, err
	}

	return IEEEFloat32BitMonoralSample(math.Float32frombits(binary.LittleEndian.Uint32(b[:]))), nil
}

type IEEEFloat32BitStereoSample struct{ L, R float32 }

func (s IEEEFloat32BitStereoSample) PutSamples(p []byte) {
	_ = p[7] // early bounds check to guarantee safety of writes below
	binary.LittleEndian.PutUint32(p[0:4], math.Float32bits(s.L))
	binary.LittleEndian.PutUint32(p[4:8], math.Float32bits(s.R))
}

func (s IEEEFloat32BitStereoSample) ByteSize() int {
	return 8
}

type IEEEFloat32BitStereoSampleParser struct{}

var _ PCMSampleParser[IEEEFloat32BitStereoSample] = IEEEFloat32BitStereoSampleParser{}

func (IEEEFloat32BitStereoSampleParser) ParseFromReader(r io.Reader) (IEEEFloat32BitStereoSample, error) {
	var b [8]byte
	_, err := io.ReadFull(r, b[:])
	if err != nil {
		return IEEEFloat32BitStereoSample{}, err
	}

	return IEEEFloat32BitStereoSample{
		L: math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])),
		R: math.Float32frombits(binary.LittleEndian.Uint32(b[4:8])),
	}, nil
}

func decode24bitSignedInt(b [3]byte) int32 {
	v := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16
	return (v << 8) >> 8 // sign extension
}

func encode16bitSignedInt(s16 int16) (u16 uint16) {
	negative := s16 < 0
	if negative {
		s16 &= 32767 // ^uint16(1<<15)
	}

	u16 = uint16(s16)
	if negative {
		u16 |= 1 << 15
	}
	return
}

func decode16bitSignedInt(u16 uint16) (s16 int16) {
	if negative := (u16 & (1 << 15)) != 0; negative {
		s16 = math.MinInt16 // to set negative flag
	}
	s16 |= int16(u16 & 32767) // ^uint16(1<<15)
	return
}
