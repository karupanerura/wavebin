package wavebin_test

import (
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

func TestBlockAlign(t *testing.T) {
	tests := []struct {
		channels wavebin.Channels
		bits     wavebin.SignificantBitsPerSample
		expected uint16
	}{
		{wavebin.MonoralChannels, 8, 1},
		{wavebin.StereoChannels, 16, 4},
		{wavebin.StereoChannels, 24, 6},
		{wavebin.StereoChannels, 32, 8},
		{wavebin.MonoralChannels, 12, 2},
		{wavebin.StereoChannels, 12, 4},
		{wavebin.StereoChannels, 20, 6},
		{wavebin.StereoChannels, 4, 2},
	}
	for _, tt := range tests {
		f := wavebin.NewPCMMetaFormat(tt.channels, 44100, tt.bits)
		if got := f.BlockAlign(); got != tt.expected {
			t.Errorf("BlockAlign of %d channels, %d bits should be %d but got: %d", tt.channels, tt.bits, tt.expected, got)
		}
		if got, expected := f.AverageBytesPerSecond(), 44100*uint32(tt.expected); got != expected {
			t.Errorf("AverageBytesPerSecond of %d channels, %d bits should be %d but got: %d", tt.channels, tt.bits, expected, got)
		}
	}
}
