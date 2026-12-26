package application

import (
	"bytes"
	"encoding/base32"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TrialSymbol encodes only a synthetic order. The prefix is distinct from both
// school card codes and payment network payloads.
func TrialSymbol(id value.ID) ([]byte, error) {
	var payload [31]byte
	copy(payload[:], "TEST:")
	base32.StdEncoding.WithPadding(base32.NoPadding).Encode(payload[5:], id[:])
	grid := makeSymbol(symbolWords(payload))
	const scale = 8
	img := image.NewGray(image.Rect(0, 0, (side+8)*scale, (side+8)*scale))
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			row, col := y/scale-4, x/scale-4
			if row < 0 || col < 0 || row >= side || col >= side || !grid[row][col] {
				img.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, fmt.Errorf("encode trial symbol: %w", err)
	}
	return out.Bytes(), nil
}
