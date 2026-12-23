package seed

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
)

const portraitSize = 240

type portrait struct {
	Background string `json:"background"`
	Shirt      string `json:"shirt"`
	Skin       string `json:"skin"`
	Hair       string `json:"hair"`
	Long       bool   `json:"long"`
}

func (p portrait) encode() ([]byte, error) {
	var colors [4]color.RGBA
	for i, hex := range []string{p.Background, p.Shirt, p.Skin, p.Hair} {
		parsed, err := parseColor(hex)
		if err != nil {
			return nil, err
		}
		colors[i] = parsed
	}
	background, shirt, skin, hair := colors[0], colors[1], colors[2], colors[3]

	img := image.NewRGBA(image.Rect(0, 0, portraitSize, portraitSize))
	fillEllipse(img, 120, 120, 200, 200, background)
	if p.Long {
		fillEllipse(img, 120, 125, 56, 72, hair)
	}
	fillEllipse(img, 120, 245, 84, 70, shirt)
	fillEllipse(img, 120, 165, 18, 30, skin)
	fillEllipse(img, 120, 98, 44, 52, hair)
	fillEllipse(img, 120, 116, 38, 44, skin)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fillEllipse(img *image.RGBA, centerX, centerY, radiusX, radiusY int, fill color.RGBA) {
	for y := 0; y < portraitSize; y++ {
		for x := 0; x < portraitSize; x++ {
			dx := (x - centerX) * radiusY
			dy := (y - centerY) * radiusX
			limit := radiusX * radiusY
			if dx*dx+dy*dy <= limit*limit {
				img.SetRGBA(x, y, fill)
			}
		}
	}
}

func parseColor(hex string) (color.RGBA, error) {
	var r, g, b uint8
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return color.RGBA{}, fmt.Errorf("culoare invalida %q: %w", hex, err)
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}
