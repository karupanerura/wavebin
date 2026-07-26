# github.com/karupanerura/wavebin ![](https://github.com/karupanerura/wavebin/workflows/test/badge.svg?branch=main) [![Go Reference](https://pkg.go.dev/badge/github.com/karupanerura/wavebin.svg)](https://pkg.go.dev/github.com/karupanerura/wavebin) [![codecov.io](https://codecov.io/github/karupanerura/wavebin/coverage.svg?branch=main)](https://codecov.io/github/karupanerura/wavebin?branch=main)

Go module implementing for WAVE binary format.

# Features

* Construct WAVE data structure
* Write WAVE data structure
  * Can write WAVE data from io.Reader
* Parse WAVE binary to data structure

# Motivation

There has never been a library that can be used without pre-determining the binary size in Go.

# Requirements

Go 1.21 or later, and [riffbin](https://github.com/karupanerura/riffbin) v0.2.0 or later.
riffbin v0.2.0 reworked its API around the RIFF specification, so wavebin no longer builds
against earlier versions.

# Examples

## Example1: write WAVE file

```go
_, err := riffbin.NewCompletedChunkWriter(w).WriteChunk(
	wavebin.CreateCompletedRIFF(
		&wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
		},
		[]byte{...},
	),
)
```

## Example2: write WAVE file from io.Reader

```go
w, err := riffbin.NewIncompleteChunkWriter(f)
if err != nil {
	panic(err)
}

_, err = w.WriteChunk(
	wavebin.CreateIncompleteRIFF(
		&wavebin.ExtendedFormatChunk{
			MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
		},
		r,
	),
)
```

## Example3: write WAVE file to io.WriteCloser

```go
w, err := wavebin.CreateSampleWriter(f, &wavebin.ExtendedFormatChunk{
		MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
})
if err != nil {
	panic(err)
}

// write samples
max := 2000 * int(math.Ceil(44100/440))
for i := 0; i < max; i++ {
	b := byte(math.Floor((float64(i) / float64(max)) * 192.0 * (1.0 + math.Sin(2.0*math.Pi*float64(i)/(44100/440))) / 2.0))
	_, err = w.Write([]byte{b})
	if err != nil {
		panic(err)
	}
}

err = w.Close()
if err != nil {
	panic(err)
}
```

## Example3.5: read a WAVE file

`ParseWaveRIFF` validates the file against the WAVE specification: the format chunk must
precede the sample data, no chunk may appear twice, the block align and average bytes per
second must agree with the rest of the format, the sample data must hold whole frames, and
every format other than uncompressed PCM needs a `fact` chunk. `JUNK` and `PAD ` are skipped.

```go
f, err := os.Open("sample.wav")
if err != nil {
	panic(err)
}
defer f.Close()

riffChunk, err := riffbin.ReadSections(f)
if err != nil {
	panic(err)
}

format, info, fact, samples, err := wavebin.ParseWaveRIFF(riffChunk, false)
if err != nil {
	panic(err)
}

fmt.Println(format.Channels(), format.SamplesPerSecond(), format.SignificantBitsPerSample())
if info != nil {
	fmt.Println(info.Data[wavebin.InfoArtistIART])
}
if fact != nil {
	fmt.Println(fact.SampleLength)
}
io.Copy(io.Discard, samples.Body())
```

Pass `true` as the second argument to skip chunks wavebin does not recognize instead of
reporting `ErrUnknownChunk`.

## Example4: write WAVE file to io.WriteCloser with PCMWriter

```go
w, err := wavebin.CreateSampleWriter(f, &wavebin.ExtendedFormatChunk{
		MetaFormat: wavebin.NewPCMMetaFormat(wavebin.StereoChannels, 44100, 16),
})
if err != nil {
	panic(err)
}

bw := bufio.NewWriter(w) // bufio for performance
pcmWriter := &wavebin.PCMWriter[wavebin.PCM16BitStereoSample]{W: bw}

// write samples
max := 2000 * int(math.Ceil(44100/440))
for i := 0; i < max; i++ {
    sample := wavebin.PCM16BitStereoSample{
		L: int16(math.Floor((float64(i) / float64(max)) * 32767 * math.Sin(2.0*math.Pi*float64(i)/(44100/440)))),
		R: int16(math.Floor((float64(i) / float64(max)) * 32767 * math.Sin(2.0*math.Pi*float64(i)/(44100/110)))),
	}
	_, err = pcmWriter.WriteSamples(sample)
	if err != nil {
		panic(err)
	}
}
err = bw.Flush()
if err != nil {
	panic(err)
}

err = w.Close()
if err != nil {
	panic(err)
}
```
