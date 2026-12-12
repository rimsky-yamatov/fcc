// Package bin writes flat binary images for bare-metal targets.
package bin

import "github.com/rimsky-yamatov/fcc/internal/link"

func alignUp(n, a uint64) uint64 { return (n + a - 1) / a * a }

// Write resolves img at base and returns the raw bytes: code followed by the
// initialised data. Zero-initialised data is not stored; the loader (or
// start-up code) must clear it. The entry point is returned as an address.
func Write(img *link.Image, base uint64) ([]byte, uint64, error) {
	dataOff := alignUp(uint64(len(img.Text)), 16)
	textVA := base
	dataVA := base + dataOff
	if err := img.Apply(textVA, dataVA, nil); err != nil {
		return nil, 0, err
	}
	out := make([]byte, 0, int(dataOff)+len(img.Data))
	out = append(out, img.Text...)
	for uint64(len(out)) < dataOff {
		out = append(out, 0)
	}
	out = append(out, img.Data...)
	return out, textVA + uint64(img.Entry), nil
}
