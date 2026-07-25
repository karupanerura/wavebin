package wavebin

import (
	"io"
)

type PCMWriter[T PCMSample] struct {
	W io.Writer
}

func (w *PCMWriter[T]) WriteSamples(samples ...T) (n int64, err error) {
	var buf [64]byte
	var bufLen int
	for _, sample := range samples {
		byteSize := sample.ByteSize()
		if len(buf)-bufLen < byteSize {
			// flush
			var nn int
			nn, err = w.W.Write(buf[:bufLen])
			n += int64(nn)
			if err != nil {
				return
			}

			bufLen = 0
		}
		if byteSize > len(buf) {
			// too large for the buffer: write it directly
			b := make([]byte, byteSize)
			sample.PutSamples(b)

			var nn int
			nn, err = w.W.Write(b)
			n += int64(nn)
			if err != nil {
				return
			}

			continue
		}

		sample.PutSamples(buf[bufLen:])
		bufLen += byteSize
	}
	if bufLen > 0 {
		// flush
		var nn int
		nn, err = w.W.Write(buf[:bufLen])
		n += int64(nn)
	}

	return
}
