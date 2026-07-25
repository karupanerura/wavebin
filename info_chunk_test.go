package wavebin_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/karupanerura/riffbin"
	"github.com/karupanerura/wavebin"
)

func TestInfoChunk(t *testing.T) {
	t.Run("SortedAndPadded", func(t *testing.T) {
		infoChunk := &wavebin.InfoChunk{Data: map[wavebin.InfoKey]string{
			wavebin.InfoTitleINAM:   "B",
			wavebin.InfoArtistIART:  "AAA",
			wavebin.InfoCommentICMT: "CC",
		}}

		expected := &riffbin.ListChunk{
			ListType: [4]byte{'I', 'N', 'F', 'O'},
			Payload: []riffbin.Chunk{
				&riffbin.OnMemorySubChunk{
					ID:      [4]byte{'I', 'A', 'R', 'T'},
					Payload: []byte("AAA\x00"),
				},
				&riffbin.OnMemorySubChunk{
					ID:      [4]byte{'I', 'C', 'M', 'T'},
					Payload: []byte("CC\x00\x00"),
				},
				&riffbin.OnMemorySubChunk{
					ID:      [4]byte{'I', 'N', 'A', 'M'},
					Payload: []byte("B\x00"),
				},
			},
		}

		// the output must be deterministic: same bytes on every call
		for i := 0; i < 10; i++ {
			if df := cmp.Diff(expected, infoChunk.Chunk(), cmpopts.IgnoreUnexported(riffbin.OnMemorySubChunk{})); df != "" {
				t.Fatalf("unexpected chunk: %s", df)
			}
		}
	})
	t.Run("EmptyValue", func(t *testing.T) {
		infoChunk := &wavebin.InfoChunk{Data: map[wavebin.InfoKey]string{
			wavebin.InfoArtistIART: "",
		}}

		expected := &riffbin.ListChunk{
			ListType: [4]byte{'I', 'N', 'F', 'O'},
			Payload: []riffbin.Chunk{
				&riffbin.OnMemorySubChunk{
					ID:      [4]byte{'I', 'A', 'R', 'T'},
					Payload: []byte("\x00\x00"),
				},
			},
		}
		if df := cmp.Diff(expected, infoChunk.Chunk(), cmpopts.IgnoreUnexported(riffbin.OnMemorySubChunk{})); df != "" {
			t.Errorf("unexpected chunk: %s", df)
		}
	})
	t.Run("RoundTrip", func(t *testing.T) {
		data := map[wavebin.InfoKey]string{
			wavebin.InfoTitleINAM:   "Title",
			wavebin.InfoArtistIART:  "AAA",
			wavebin.InfoCommentICMT: "",
		}

		riffChunk := wavebin.CreateCompletedRIFF(
			&wavebin.ExtendedFormatChunk{
				MetaFormat: wavebin.NewPCMMetaFormat(wavebin.MonoralChannels, 44100, 8),
			},
			[]byte{0x7F, 0x80},
			&wavebin.InfoChunk{Data: data},
		)

		_, infoChunk, _, _, err := wavebin.ParseWaveRIFF(riffChunk, false)
		if err != nil {
			t.Fatal(err)
		}
		if infoChunk == nil {
			t.Fatal("infoChunk should not be nil")
		}
		if df := cmp.Diff(data, infoChunk.Data); df != "" {
			t.Errorf("unexpected info data: %s", df)
		}
	})
}
