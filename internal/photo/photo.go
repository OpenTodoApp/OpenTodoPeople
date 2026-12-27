// Package photo makes a small square picture of someone, or a smaller copy of the whole, out of any picture, and nothing
// else of it: what a camera writes beside the picture, such as where it was taken, does not stay.
package photo

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // read
	"image/jpeg"
	_ "image/png" // read
	"sync"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // read
)

// Size is the side of the picture made, in pixels.
const Size = 384

// MaxPixels is the largest picture read: a small file can say it is huge.
const MaxPixels = 50_000_000

// ErrNot is not a picture that can be read.
var ErrNot = errors.New("not a JPEG, PNG, GIF or WebP picture, or too large")

// Type is what Make makes.
const Type = "image/jpeg"

// open is one picture at a time: a large one takes some hundreds of megabytes while it is read, and several sent at once
// would be more than a small server has.
var open sync.Mutex

// Make reads a picture and returns the middle of it, small and square.
func Make(data []byte) ([]byte, error) {
	open.Lock()
	defer open.Unlock()
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width*c.Height > MaxPixels {
		return nil, ErrNot
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNot
	}
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	// Above the middle in a tall picture: faces are.
	at := image.Pt(b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/3)
	size := min(Size, side)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(out, out.Bounds(), src, image.Rectangle{Min: at, Max: at.Add(image.Pt(side, side))}, draw.Over, nil)
	upright := turn(out, orientation(data))
	var w bytes.Buffer
	err = jpeg.Encode(&w, upright, &jpeg.Options{Quality: 84})
	return w.Bytes(), err
}

// Whole and Small are the longest sides of the two pictures Pair makes.
const (
	Whole = 1600
	Small = 480
)

// Pair reads a picture and returns all of it twice, as large as a screen shows it and small for a list, upright, with
// the width and height of the first.
func Pair(data []byte) (whole, small []byte, width, height int, err error) {
	open.Lock()
	defer open.Unlock()
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width*c.Height > MaxPixels {
		return nil, nil, 0, 0, ErrNot
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, 0, 0, ErrNot
	}
	how := orientation(data)
	encode := func(side int) ([]byte, image.Rectangle, error) {
		b := src.Bounds()
		long := max(b.Dx(), b.Dy())
		side = min(side, long)
		out := image.NewRGBA(image.Rect(0, 0, max(1, b.Dx()*side/long), max(1, b.Dy()*side/long)))
		draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		xdraw.CatmullRom.Scale(out, out.Bounds(), src, b, draw.Over, nil)
		upright := turn(out, how)
		var w bytes.Buffer
		err := jpeg.Encode(&w, upright, &jpeg.Options{Quality: 82})
		return w.Bytes(), upright.Bounds(), err
	}
	small, _, err = encode(Small)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	whole, size, err := encode(Whole)
	return whole, small, size.Dx(), size.Dy(), err
}

// turn puts a picture upright, as its camera said it was held.
func turn(in *image.RGBA, how int) image.Image {
	if how < 2 || how > 8 {
		return in
	}
	w, h := in.Bounds().Dx(), in.Bounds().Dy()
	size := image.Rect(0, 0, w, h)
	if how > 4 { // on its side
		size = image.Rect(0, 0, h, w)
	}
	out := image.NewRGBA(size)
	for y := range size.Dy() {
		for x := range size.Dx() {
			a, b := x, y // where the pixel comes from
			switch how {
			case 2:
				a = w - 1 - x
			case 3:
				a, b = w-1-x, h-1-y
			case 4:
				b = h - 1 - y
			case 5:
				a, b = y, x
			case 6:
				a, b = y, h-1-x
			case 7:
				a, b = w-1-y, h-1-x
			case 8:
				a, b = w-1-y, x
			}
			out.SetRGBA(x, y, in.RGBAAt(a, b))
		}
	}
	return out
}

// orientation reads how a JPEG's camera was held (EXIF tag 0x0112), 1 when it does not say.
func orientation(b []byte) int {
	if len(b) < 4 || b[0] != 0xFF || b[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		size := int(b[i+2])<<8 | int(b[i+3])
		if size < 2 || i+2+size > len(b) || b[i+1] == 0xDA {
			return 1
		}
		if part := b[i+4 : i+2+size]; b[i+1] == 0xE1 && len(part) > 14 && string(part[:6]) == "Exif\x00\x00" {
			return tag(part[6:])
		}
		i += 2 + size
	}
	return 1
}

func tag(t []byte) int {
	at := func(i, n int) int {
		if i < 0 || i+n > len(t) {
			return 0
		}
		v := 0
		for k := range n {
			if t[0] == 'I' {
				v |= int(t[i+k]) << (8 * k)
			} else {
				v = v<<8 | int(t[i+k])
			}
		}
		return v
	}
	start := at(4, 4)
	for i := range min(at(start, 2), 200) {
		if e := start + 2 + 12*i; at(e, 2) == 0x0112 {
			return at(e+8, 2)
		}
	}
	return 1
}
