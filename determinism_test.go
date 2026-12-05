// Copyright ©2026 The inkmonkey Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package inkmonkey_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	fpdf "github.com/monkeysfoot/inkmonkey"
)

// solidPNG encodes a w x h PNG filled with c.
func solidPNG(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestCatalogSortEqualWidthImages checks that with SetCatalogSort(true) two
// distinct images of the same pixel width are always written in the same
// order. putimages used to sort image keys by width only, over map iteration
// order, so equal-width images landed in random order run to run.
func TestCatalogSortEqualWidthImages(t *testing.T) {
	red := solidPNG(t, 8, 4, color.RGBA{R: 255, A: 255})
	blue := solidPNG(t, 8, 6, color.RGBA{B: 255, A: 255})
	stamp := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	render := func() []byte {
		pdf := fpdf.New("P", "mm", "A4", "")
		pdf.SetCatalogSort(true)
		pdf.SetCreationDate(stamp)
		pdf.SetModificationDate(stamp)
		pdf.AddPage()
		opt := fpdf.ImageOptions{ImageType: "PNG"}
		pdf.RegisterImageOptionsReader("red", opt, bytes.NewReader(red))
		pdf.RegisterImageOptionsReader("blue", opt, bytes.NewReader(blue))
		pdf.ImageOptions("red", 10, 10, 20, 0, false, opt, 0, "")
		pdf.ImageOptions("blue", 40, 10, 20, 0, false, opt, 0, "")
		var buf bytes.Buffer
		if err := pdf.Output(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	want := render()
	for i := range 64 {
		if got := render(); !bytes.Equal(got, want) {
			t.Fatalf("render %d differs from the first render", i+1)
		}
	}
}
