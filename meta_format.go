package wavebin

import "encoding/binary"

// CompressionCode is a WAVE format tag (wFormatTag) value.
type CompressionCode uint16

// Well-known WAVE format tags.
const (
	PCMCompressionCode        CompressionCode = 0x0001 // WAVE_FORMAT_PCM
	ADPCMCompressionCode      CompressionCode = 0x0002 // WAVE_FORMAT_ADPCM (Microsoft ADPCM)
	IEEEFloatCompressionCode  CompressionCode = 0x0003 // WAVE_FORMAT_IEEE_FLOAT
	ALawCompressionCode       CompressionCode = 0x0006 // WAVE_FORMAT_ALAW
	MuLawCompressionCode      CompressionCode = 0x0007 // WAVE_FORMAT_MULAW
	MP3CompressionCode        CompressionCode = 0x0055 // WAVE_FORMAT_MPEGLAYER3
	ExtensibleCompressionCode CompressionCode = 0xFFFE // WAVE_FORMAT_EXTENSIBLE
)

// SubFormat GUIDs for WAVE_FORMAT_EXTENSIBLE in wire byte order,
// derived from KSDATAFORMAT_SUBTYPE_* ({XXXXXXXX-0000-0010-8000-00AA00389B71}).
var (
	SubFormatPCM       = [16]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}
	SubFormatIEEEFloat = [16]byte{0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}
	SubFormatALaw      = [16]byte{0x06, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}
	SubFormatMuLaw     = [16]byte{0x07, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}
)

type Channels uint16

const (
	MonoralChannels      Channels = 0x0001
	StereoChannels       Channels = 0x0002
	QuadraphonicChannels Channels = 0x0004
	SurroundChannels     Channels = 0x0006
)

type SamplesPerSecond uint32

type SignificantBitsPerSample uint16

type MetaFormat interface {
	CompressionCode() uint16
	Channels() uint16
	SamplesPerSecond() uint32
	SignificantBitsPerSample() uint16
	AverageBytesPerSecond() uint32
	BlockAlign() uint16
	ExtraField() []byte
}

type rawMetaFormat struct {
	compressionCode          uint16
	channels                 uint16
	samplesPerSecond         uint32
	significantBitsPerSample uint16
	averageBytesPerSecond    uint32
	blockAlign               uint16
	extraField               []byte
}

func (f *rawMetaFormat) CompressionCode() uint16 {
	return f.compressionCode
}

func (f *rawMetaFormat) Channels() uint16 {
	return f.channels
}

func (f *rawMetaFormat) SamplesPerSecond() uint32 {
	return f.samplesPerSecond
}

func (f *rawMetaFormat) SignificantBitsPerSample() uint16 {
	return f.significantBitsPerSample
}

func (f *rawMetaFormat) AverageBytesPerSecond() uint32 {
	return f.averageBytesPerSecond
}

func (f *rawMetaFormat) BlockAlign() uint16 {
	return f.blockAlign
}

func (f *rawMetaFormat) ExtraField() []byte {
	return f.extraField
}

// NewCustomMetaFormat creates a MetaFormat with an arbitrary compression code.
// All fields are used verbatim: blockAlign and averageBytesPerSecond are not
// derived from the other fields because their semantics depend on the codec.
func NewCustomMetaFormat(compressionCode CompressionCode, channels Channels, samplesPerSecond SamplesPerSecond, significantBitsPerSample SignificantBitsPerSample, blockAlign uint16, averageBytesPerSecond uint32, extraField []byte) MetaFormat {
	return &rawMetaFormat{
		compressionCode:          uint16(compressionCode),
		channels:                 uint16(channels),
		samplesPerSecond:         uint32(samplesPerSecond),
		significantBitsPerSample: uint16(significantBitsPerSample),
		averageBytesPerSecond:    averageBytesPerSecond,
		blockAlign:               blockAlign,
		extraField:               extraField,
	}
}

type commonMetaFormat struct {
	channels                 Channels
	samplesPerSecond         SamplesPerSecond
	significantBitsPerSample SignificantBitsPerSample
}

func (f *commonMetaFormat) Channels() uint16 {
	return uint16(f.channels)
}

func (f *commonMetaFormat) SamplesPerSecond() uint32 {
	return uint32(f.samplesPerSecond)
}

func (f *commonMetaFormat) SignificantBitsPerSample() uint16 {
	return uint16(f.significantBitsPerSample)
}

func (f *commonMetaFormat) AverageBytesPerSecond() uint32 {
	return f.SamplesPerSecond() * uint32(f.BlockAlign())
}

func (f *commonMetaFormat) BlockAlign() uint16 {
	// Each sample is stored in a whole-byte container, rounded up.
	return uint16(uint32(f.Channels()) * ((uint32(f.SignificantBitsPerSample()) + 7) / 8))
}

func (f *commonMetaFormat) ExtraField() []byte {
	return nil
}

type PCMMetaFormat struct {
	commonMetaFormat
}

func NewPCMMetaFormat(channels Channels, samplesPerSecond SamplesPerSecond, significantBitsPerSample SignificantBitsPerSample) *PCMMetaFormat {
	return &PCMMetaFormat{
		commonMetaFormat: commonMetaFormat{
			channels:                 channels,
			samplesPerSecond:         samplesPerSecond,
			significantBitsPerSample: significantBitsPerSample,
		},
	}
}

func (f *PCMMetaFormat) CompressionCode() uint16 {
	return uint16(PCMCompressionCode)
}

type IEEEFloatMetaFormat struct {
	commonMetaFormat
}

func NewIEEEFloatMetaFormat(channels Channels, samplesPerSecond SamplesPerSecond, significantBitsPerSample SignificantBitsPerSample) *IEEEFloatMetaFormat {
	return &IEEEFloatMetaFormat{
		commonMetaFormat: commonMetaFormat{
			channels:                 channels,
			samplesPerSecond:         samplesPerSecond,
			significantBitsPerSample: significantBitsPerSample,
		},
	}
}

func (f *IEEEFloatMetaFormat) CompressionCode() uint16 {
	return uint16(IEEEFloatCompressionCode)
}

type ValidBitsPerSample uint16

type ChannelMask uint32

const (
	ChannelMaskFrontLeft          ChannelMask = 0x00000001
	ChannelMaskFrontRight         ChannelMask = 0x00000002
	ChannelMaskFrontCenter        ChannelMask = 0x00000004
	ChannelMaskLowFrequency       ChannelMask = 0x00000008
	ChannelMaskBackLeft           ChannelMask = 0x00000010
	ChannelMaskBackRight          ChannelMask = 0x00000020
	ChannelMaskFrontLeftOfCenter  ChannelMask = 0x00000040
	ChannelMaskFrontRightOfCenter ChannelMask = 0x00000080
	ChannelMaskBackCenter         ChannelMask = 0x00000100
	ChannelMaskSideLeft           ChannelMask = 0x00000200
	ChannelMaskSideRight          ChannelMask = 0x00000400
	ChannelMaskTopCenter          ChannelMask = 0x00000800
	ChannelMaskTopFrontLeft       ChannelMask = 0x00001000
	ChannelMaskTopFrontCenter     ChannelMask = 0x00002000
	ChannelMaskTopFrontRight      ChannelMask = 0x00004000
	ChannelMaskTopBackLeft        ChannelMask = 0x00008000
	ChannelMaskTopBackCenter      ChannelMask = 0x00010000
	ChannelMaskTopBackRight       ChannelMask = 0x00020000
)

type ExtensibleMetaFormat struct {
	commonMetaFormat
	validBitsPerSample ValidBitsPerSample
	channelMask        ChannelMask
	subFormat          [16]byte
}

func NewExtensibleMetaFormat(channels Channels, samplesPerSecond SamplesPerSecond, significantBitsPerSample SignificantBitsPerSample, validBitsPerSample ValidBitsPerSample, channelMask ChannelMask, subFormat [16]byte) *ExtensibleMetaFormat {
	return &ExtensibleMetaFormat{
		commonMetaFormat: commonMetaFormat{
			channels:                 channels,
			samplesPerSecond:         samplesPerSecond,
			significantBitsPerSample: significantBitsPerSample,
		},
		validBitsPerSample: validBitsPerSample,
		channelMask:        channelMask,
		subFormat:          subFormat,
	}
}

func (f *ExtensibleMetaFormat) CompressionCode() uint16 {
	return uint16(ExtensibleCompressionCode)
}

func (f *ExtensibleMetaFormat) ExtraField() (b []byte) {
	b = make([]byte, 22)
	binary.LittleEndian.PutUint16(b[:2], uint16(f.validBitsPerSample))
	binary.LittleEndian.PutUint32(b[2:6], uint32(f.channelMask))
	copy(b[6:], f.subFormat[:])
	return
}
