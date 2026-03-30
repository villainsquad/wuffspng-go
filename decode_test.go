package wuffspng

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// encodePNG creates a PNG from an image using the standard library encoder.
func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// makeTestImage creates a 4x4 NRGBA image with known pixel values.
func makeTestImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	colors := []color.NRGBA{
		{R: 255, G: 0, B: 0, A: 255},   // red
		{R: 0, G: 255, B: 0, A: 255},   // green
		{R: 0, G: 0, B: 255, A: 255},   // blue
		{R: 255, G: 255, B: 0, A: 255}, // yellow
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetNRGBA(x, y, colors[y])
		}
	}
	return img
}

func TestDecode(t *testing.T) {
	original := makeTestImage()
	data, err := encodePNG(original)
	if err != nil {
		t.Fatalf("failed to encode test PNG: %v", err)
	}

	decoded, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.Bounds() != original.Bounds() {
		t.Fatalf("bounds mismatch: got %v, want %v", decoded.Bounds(), original.Bounds())
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			got := decoded.NRGBAAt(x, y)
			want := original.NRGBAAt(x, y)
			if got != want {
				t.Errorf("pixel (%d,%d): got %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestDecodeRaw(t *testing.T) {
	original := makeTestImage()
	data, err := encodePNG(original)
	if err != nil {
		t.Fatalf("failed to encode test PNG: %v", err)
	}

	pixels, w, h, err := DecodeRaw(data)
	if err != nil {
		t.Fatalf("DecodeRaw failed: %v", err)
	}

	if w != 4 || h != 4 {
		t.Fatalf("dimensions mismatch: got %dx%d, want 4x4", w, h)
	}

	expectedLen := 4 * 4 * 4 // width * height * 4 bytes per pixel
	if len(pixels) != expectedLen {
		t.Fatalf("pixel buffer length: got %d, want %d", len(pixels), expectedLen)
	}

	// Check first row is red (255, 0, 0, 255)
	for x := 0; x < 4; x++ {
		off := x * 4
		if pixels[off] != 255 || pixels[off+1] != 0 || pixels[off+2] != 0 || pixels[off+3] != 255 {
			t.Errorf("pixel (row 0, col %d): got RGBA(%d,%d,%d,%d), want (255,0,0,255)",
				x, pixels[off], pixels[off+1], pixels[off+2], pixels[off+3])
		}
	}
}

func TestDecodeEmptyInput(t *testing.T) {
	_, err := Decode(nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}

	_, err = Decode([]byte{})
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestDecodeRawEmptyInput(t *testing.T) {
	_, _, _, err := DecodeRaw(nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}

	_, _, _, err = DecodeRaw([]byte{})
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestDecodeInvalidPNG(t *testing.T) {
	_, err := Decode([]byte{0x00, 0x01, 0x02, 0x03})
	if err == nil {
		t.Fatal("expected error for invalid PNG data")
	}
}

func BenchmarkDecode(b *testing.B) {
	original := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			original.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x), G: uint8(y), B: 128, A: 255,
			})
		}
	}
	data, err := encodePNG(original)
	if err != nil {
		b.Fatalf("failed to encode benchmark PNG: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := Decode(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}
