package photo

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{255, 0, 0, 255} // red at the left
			if x >= w/2 {
				c = color.RGBA{0, 0, 255, 255}
			}
			im.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestMake(t *testing.T) {
	// The camera was held a quarter turn to the right (6), and wrote where it was.
	exif := []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00 GPS SECRET")
	plain := picture(t, 800, 600)
	held := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(exif) + 2)}, exif...)
	held = append(held, plain[2:]...)
	out, err := Make(held)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("SECRET")) {
		t.Error("what the camera wrote stayed")
	}
	im, _, err := image.Decode(bytes.NewReader(out))
	if err != nil || im.Bounds().Dx() != Size || im.Bounds().Dy() != Size {
		t.Fatalf("%v %v", im.Bounds(), err)
	}
	if r, _, b, _ := im.At(Size/2, 20).RGBA(); r < b {
		t.Error("the left is not at the top after a quarter turn")
	}
	// The whole of it, upright, twice.
	whole, small, w, h, err := Pair(held)
	if err != nil || w != 600 || h != 800 || bytes.Contains(whole, []byte("SECRET")) {
		t.Fatalf("%dx%d %v", w, h, err)
	}
	im, _, err = image.Decode(bytes.NewReader(small))
	if err != nil || im.Bounds().Dx() != 360 || im.Bounds().Dy() != Small {
		t.Fatalf("%v %v", im.Bounds(), err)
	}
	if r, _, b, _ := im.At(180, 20).RGBA(); r < b {
		t.Error("the left is not at the top after a quarter turn")
	}
	for _, bad := range [][]byte{nil, []byte("<svg onload=alert(1)>"), plain[:100]} {
		if _, err := Make(bad); err == nil {
			t.Errorf("read %q", bad)
		}
	}
}
