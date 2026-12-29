//go:build cgo && libdeflate
// +build cgo,libdeflate

package osmblob

import (
	"slices"

	"github.com/4kills/go-libdeflate/v2"
)

func zlibDecompress(data []byte, rawSize int64, out []byte) ([]byte, error) {
	dc, err := libdeflate.NewDecompressor()
	if err != nil {
		return out, err
	}
	defer dc.Close()

	out = slices.Grow(out, int(rawSize))[:rawSize]
	if out == nil {
		out = make([]byte, int(rawSize))
	}
	_, out, err = dc.Decompress(data, out, libdeflate.ModeZlib)
	if err != nil {
		return out, err
	}

	return out, nil
}
