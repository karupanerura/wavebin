package wavebin_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/karupanerura/wavebin"
)

func TestBasicFormatChunk(t *testing.T) {
	f := wavebin.BasicFormatChunk{
		MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
	}

	expected := []byte{
		0x01, 0x00, // Compression Code (Linear PCM)
		0x01, 0x00, // Number of channels (Monoral)
		0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
		0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
		0x01, 0x00, // Block align (8bit/Monoral)
	}
	if !bytes.Equal(f.Bytes(), expected) {
		t.Errorf("Invalid Bytes: %v", f.Bytes())
		t.Log(hex.Dump(f.Bytes()))
		t.Log(hex.Dump(expected))
	}
}

func TestExtendedFormatChunk(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		f := wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
		}

		expected := []byte{
			0x01, 0x00, // Compression Code (Linear PCM)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
			0x01, 0x00, // Block align (8bit/Monoral)
			0x08, 0x00, // Significant bits per sample (8bit)
		}
		if !bytes.Equal(f.Bytes(), expected) {
			t.Errorf("Invalid Bytes: %v", f.Bytes())
			t.Log(hex.Dump(f.Bytes()))
			t.Log(hex.Dump(expected))
		}
	})
	t.Run("WithExtraField", func(t *testing.T) {
		f := wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewExtensibleMetaFormat(wavebin.MonoralChannels, 44100, 8, 8, wavebin.ChannelMaskFrontCenter, [16]byte{
				0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
				0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10,
			}),
		}

		expected := []byte{
			0xFE, 0xFF, // Compression Code (Extensible)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
			0x01, 0x00, // Block align (8bit/Monoral)
			0x08, 0x00, // Significant bits per sample (8bit)
			0x16, 0x00, // extra field size
			0x08, 0x00, // ValidBitsPerSample
			0x04, 0x00, 0x00, 0x00, // ChannelMask (FrontCenter)
			0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, // SubFormatChunk
			0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10,
		}
		if !bytes.Equal(f.Bytes(), expected) {
			t.Errorf("Invalid Bytes: %v", f.Bytes())
			t.Log(hex.Dump(f.Bytes()))
			t.Log(hex.Dump(expected))
		}
	})
	t.Run("IEEEFloat", func(t *testing.T) {
		f := wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewIEEEFloatMetaFormat(wavebin.MonoralChannels, 44100, 32),
		}

		expected := []byte{
			0x03, 0x00, // Compression Code (IEEE float)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x10, 0xB1, 0x02, 0x00, // Average bytes per second (44.1Hz/Monoral/32bit)
			0x04, 0x00, // Block align (32bit/Monoral)
			0x20, 0x00, // Significant bits per sample (32bit)
			0x00, 0x00, // Extra field size (cbSize is required for non-PCM formats)
		}
		if !bytes.Equal(f.Bytes(), expected) {
			t.Errorf("Invalid Bytes: %v", f.Bytes())
			t.Log(hex.Dump(f.Bytes()))
			t.Log(hex.Dump(expected))
		}
	})
}

func TestBasicFormatChunkReadFrom(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		payload := []byte{
			0x01, 0x00, // Compression Code (Linear PCM)
			0x02, 0x00, // Number of channels (Stereo)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x10, 0xB1, 0x02, 0x00, // Average bytes per second (44.1Hz/Stereo/16bit)
			0x04, 0x00, // Block align (16bit/Stereo)
		}

		f := &wavebin.BasicFormatChunk{}
		n, err := f.ReadFrom(bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		if n != 14 {
			t.Errorf("n should be 14 but got: %d", n)
		}
		if f.SignificantBitsPerSample() != 16 {
			t.Errorf("SignificantBitsPerSample should be 16 but got: %d", f.SignificantBitsPerSample())
		}
	})
	t.Run("ZeroChannels", func(t *testing.T) {
		payload := []byte{
			0x01, 0x00, // Compression Code (Linear PCM)
			0x00, 0x00, // Number of channels (invalid)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x44, 0xAC, 0x00, 0x00, // Average bytes per second
			0x01, 0x00, // Block align
		}

		f := &wavebin.BasicFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(payload)); !errors.Is(err, wavebin.ErrUnexpectedChannels) {
			t.Errorf("should be ErrUnexpectedChannels but got: %v", err)
		}
	})
	t.Run("TooLargeBlockAlign", func(t *testing.T) {
		payload := []byte{
			0x01, 0x00, // Compression Code (Linear PCM)
			0x01, 0x00, // Number of channels (Monoral)
			0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
			0x44, 0xAC, 0x00, 0x00, // Average bytes per second
			0x00, 0x20, // Block align (8192: implies 65536 bits per sample)
		}

		f := &wavebin.BasicFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(payload)); !errors.Is(err, wavebin.ErrUnexpectedBlockAlign) {
			t.Errorf("should be ErrUnexpectedBlockAlign but got: %v", err)
		}
	})
}

func TestExtendedFormatChunkReadFrom(t *testing.T) {
	pcm16bytes := []byte{
		0x01, 0x00, // Compression Code (Linear PCM)
		0x01, 0x00, // Number of channels (Monoral)
		0x44, 0xAC, 0x00, 0x00, // Sample rate (44.1Hz)
		0x44, 0xAC, 0x00, 0x00, // Average bytes per second (44.1Hz/Monoral)
		0x01, 0x00, // Block align (8bit/Monoral)
		0x08, 0x00, // Significant bits per sample (8bit)
	}

	t.Run("SixteenBytes", func(t *testing.T) {
		f := &wavebin.ExtendedFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(pcm16bytes)); err != nil {
			t.Fatal(err)
		}
		if len(f.ExtraField()) != 0 {
			t.Errorf("ExtraField should be empty but got: %v", f.ExtraField())
		}
	})
	t.Run("EighteenBytesWithZeroCbSize", func(t *testing.T) {
		payload := append(append([]byte{}, pcm16bytes...), 0x00, 0x00)

		f := &wavebin.ExtendedFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(payload)); err != nil {
			t.Fatal(err)
		}
		if len(f.ExtraField()) != 0 {
			t.Errorf("ExtraField should be empty but got: %v", f.ExtraField())
		}
	})
	t.Run("TruncatedCbSize", func(t *testing.T) {
		payload := append(append([]byte{}, pcm16bytes...), 0x00)

		f := &wavebin.ExtendedFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(payload)); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}
	})
	t.Run("TruncatedExtraField", func(t *testing.T) {
		payload := append(append([]byte{}, pcm16bytes...), 0x0A, 0x00, 0x01, 0x02, 0x03) // cbSize=10 but only 3 bytes follow

		f := &wavebin.ExtendedFormatChunk{}
		if _, err := f.ReadFrom(bytes.NewReader(payload)); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("should be io.ErrUnexpectedEOF but got: %v", err)
		}
	})
	t.Run("BrokenReader", func(t *testing.T) {
		errBroken := errors.New("broken")
		r := io.MultiReader(bytes.NewReader(pcm16bytes), iotest.ErrReader(errBroken))

		f := &wavebin.ExtendedFormatChunk{}
		if _, err := f.ReadFrom(r); !errors.Is(err, errBroken) {
			t.Errorf("should be errBroken but got: %v", err)
		}
	})
}
