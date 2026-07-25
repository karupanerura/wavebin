package wavebin_test

import (
	"bytes"
	"testing"

	"github.com/karupanerura/wavebin"
)

func TestPCMMetaFormat(t *testing.T) {
	f := wavebin.NewPCMMetaFormat(wavebin.StereoChannels, 44100, 16)

	if f.AverageBytesPerSecond() != 176400 {
		t.Errorf("AverageBytesPerSecond should be 176400 but got: %d", f.AverageBytesPerSecond())
	}
	if f.BlockAlign() != 4 {
		t.Errorf("BlockAlign should be 4 but got: %d", f.BlockAlign())
	}
}

func TestBlockAlignRoundsUpToWholeBytes(t *testing.T) {
	f := wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 12)

	if f.BlockAlign() != 2 {
		t.Errorf("BlockAlign should be 2 but got: %d", f.BlockAlign())
	}
	if f.AverageBytesPerSecond() != 88200 {
		t.Errorf("AverageBytesPerSecond should be 88200 but got: %d", f.AverageBytesPerSecond())
	}
}

func TestNewCustomMetaFormat(t *testing.T) {
	extraField := []byte{0x01, 0x02}
	f := wavebin.NewCustomMetaFormat(wavebin.MuLawCompressionCode, wavebin.MonoralChannels, 8000, 8, 1, 8000, extraField)

	if f.CompressionCode() != uint16(wavebin.MuLawCompressionCode) {
		t.Errorf("CompressionCode should be %d but got: %d", wavebin.MuLawCompressionCode, f.CompressionCode())
	}
	if f.Channels() != 1 {
		t.Errorf("Channels should be 1 but got: %d", f.Channels())
	}
	if f.SamplesPerSecond() != 8000 {
		t.Errorf("SamplesPerSecond should be 8000 but got: %d", f.SamplesPerSecond())
	}
	if f.SignificantBitsPerSample() != 8 {
		t.Errorf("SignificantBitsPerSample should be 8 but got: %d", f.SignificantBitsPerSample())
	}
	if f.BlockAlign() != 1 {
		t.Errorf("BlockAlign should be 1 but got: %d", f.BlockAlign())
	}
	if f.AverageBytesPerSecond() != 8000 {
		t.Errorf("AverageBytesPerSecond should be 8000 but got: %d", f.AverageBytesPerSecond())
	}
	if !bytes.Equal(f.ExtraField(), extraField) {
		t.Errorf("ExtraField should be %v but got: %v", extraField, f.ExtraField())
	}
}

func TestCompressionCodes(t *testing.T) {
	for _, tt := range []struct {
		code     wavebin.CompressionCode
		expected uint16
	}{
		{wavebin.PCMCompressionCode, 0x0001},
		{wavebin.ADPCMCompressionCode, 0x0002},
		{wavebin.IEEEFloatCompressionCode, 0x0003},
		{wavebin.ALawCompressionCode, 0x0006},
		{wavebin.MuLawCompressionCode, 0x0007},
		{wavebin.MP3CompressionCode, 0x0055},
		{wavebin.ExtensibleCompressionCode, 0xFFFE},
	} {
		if uint16(tt.code) != tt.expected {
			t.Errorf("compression code should be %#04x but got: %#04x", tt.expected, uint16(tt.code))
		}
	}
}

func TestSubFormatGUIDs(t *testing.T) {
	guidTail := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}
	for _, tt := range []struct {
		name      string
		subFormat [16]byte
		code      wavebin.CompressionCode
	}{
		{"PCM", wavebin.SubFormatPCM, wavebin.PCMCompressionCode},
		{"IEEEFloat", wavebin.SubFormatIEEEFloat, wavebin.IEEEFloatCompressionCode},
		{"ALaw", wavebin.SubFormatALaw, wavebin.ALawCompressionCode},
		{"MuLaw", wavebin.SubFormatMuLaw, wavebin.MuLawCompressionCode},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if tt.subFormat[0] != byte(tt.code) || tt.subFormat[1] != byte(tt.code>>8) {
				t.Errorf("SubFormat should begin with compression code %#04x but got: %v", uint16(tt.code), tt.subFormat[:2])
			}
			if !bytes.Equal(tt.subFormat[2:], guidTail[2:]) {
				t.Errorf("SubFormat should end with the KSDATAFORMAT_SUBTYPE tail but got: %v", tt.subFormat[2:])
			}
		})
	}
}
