package server

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"sync"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
)

// The demo's photos are drawn here: nobody's real picture, and nothing to fetch.

type demoPicture struct {
	whole, small  []byte
	width, height int
}

// demoPictures are drawn once for all the visitors.
var demoPictures = sync.OnceValue(func() map[string]demoPicture {
	all := map[string]demoPicture{}
	for name, paint := range map[string]func(x, y float64) color.RGBA{"sea": paintSea, "hills": paintHills, "balcony": paintBalcony, "river": paintRiver} {
		const w, h = 1200, 900
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				im.SetRGBA(x, y, paint(float64(x)/h, float64(y)/h))
			}
		}
		var b bytes.Buffer
		if jpeg.Encode(&b, im, &jpeg.Options{Quality: 92}) != nil {
			continue
		}
		var p demoPicture
		var err error
		if p.whole, p.small, p.width, p.height, err = photo.Pair(b.Bytes()); err == nil {
			all[name] = p
		}
	}
	return all
})

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255} // #nosec G115 -- each is a byte of it
}

// blend goes from one colour to another, t from 0 to 1.
func blend(a, b color.RGBA, t float64) color.RGBA {
	t = min(1, max(0, t))
	of := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{of(a.R, b.R), of(a.G, b.G), of(a.B, b.B), 255}
}

// over lays a colour on what is under it, with a soft edge: in is how far inside the shape the point is.
func over(under, c color.RGBA, in float64) color.RGBA { return blend(under, c, in*500+0.5) }

// The points go from 0 to 4/3 across and from 0 to 1 down.

func paintSea(x, y float64) color.RGBA {
	c := blend(rgb(0xf7b267), rgb(0xf4845f), y*1.6)
	c = over(c, rgb(0xfff1cf), 0.085-math.Hypot(x-0.92, y-0.47))
	if y > 0.55 {
		c = blend(rgb(0x3a6b7e), rgb(0x173f52), (y-0.55)*2.4)
		if math.Abs(x-0.92) < 0.03+0.07*math.Sin(y*160)*(y-0.5) {
			c = blend(c, rgb(0xfbd9a0), 0.65)
		}
	}
	c = over(c, rgb(0xfaf5ea), min(x-0.44, 0.62-y, (y-0.24)*0.5-(x-0.44)))    // the sail
	c = over(c, rgb(0xe3d3b8), min(0.425-x, 0.62-y, (y-0.32)*0.38-(0.425-x))) // the jib
	c = over(c, rgb(0x5a2a27), min(y-0.64, 0.70-y, x-0.27-(y-0.64)*0.9, 0.68-(y-0.64)*0.9-x))
	return c
}

func paintHills(x, y float64) color.RGBA {
	c := blend(rgb(0xbfe0ee), rgb(0xf3efdc), y*1.7)
	c = over(c, rgb(0xfff8e1), 0.06-math.Hypot(x-0.3, y-0.2))
	c = over(c, rgb(0x9db8c4), y-0.42+0.1*math.Sin(x*5.2+1)+0.04*math.Sin(x*13))
	c = over(c, rgb(0x7f9e8a), y-0.56+0.07*math.Sin(x*4.1+3)+0.02*math.Sin(x*17))
	c = over(c, rgb(0x55806a), y-0.70+0.06*math.Sin(x*3.3+0.4))
	c = over(c, rgb(0x34594c), y-0.86+0.05*math.Sin(x*4.6+2))
	c = over(c, rgb(0xd97b4f), min(0.05-math.Abs(x-0.95)*0.8-(0.76-y), 0.80-y)) // a tent
	return c
}

func paintBalcony(x, y float64) color.RGBA {
	c := blend(rgb(0xf6e7d3), rgb(0xefd3b5), y)
	c = over(c, rgb(0x9cc3cf), min(x-0.52, 0.98-x, y-0.08, 0.56-y)) // a window
	c = over(c, rgb(0xfaf6ee), 0.012-math.Abs(x-0.75))
	if y > 0.56 {
		c = rgb(0xefd3b5)
	}
	for i := range 3 {
		at := 0.26 + float64(i)*0.41
		for j := range 9 { // leaves
			a := float64(j)*0.7 + float64(i)
			c = over(c, blend(rgb(0x4d7c4f), rgb(0x86a95a), float64(j)/8), 0.062-math.Hypot((x-at-0.09*math.Cos(a)), (y-0.56-0.075*math.Sin(a*1.7))*1.4))
		}
		for j := range 4 { // tomatoes
			c = over(c, rgb(0xd2492f), 0.02-math.Hypot(x-at-0.075*math.Cos(float64(j)*1.9+float64(i)), y-0.56-0.06*math.Sin(float64(j)*2.3)))
		}
		c = over(c, rgb(0xb8643f), min(y-0.66, 0.90-y, 0.115-(y-0.66)*0.16-math.Abs(x-at)))
		c = over(c, rgb(0xcb7950), min(y-0.64, 0.695-y, 0.128-math.Abs(x-at)))
	}
	return over(c, rgb(0x8a6a50), y-0.90)
}

func paintRiver(x, y float64) color.RGBA {
	c := blend(rgb(0x24365c), rgb(0xd88c7a), y*1.7)
	c = over(c, rgb(0xf6ead0), 0.045-math.Hypot(x-1.05, y-0.18))
	roof := 0.40 + 0.09*math.Mod(math.Floor(x*7.5)*0.618, 1)
	c = over(c, rgb(0x2c2f45), y-roof)
	if y > roof+0.03 && y < 0.58 && math.Mod(x*30, 1) > 0.45 && math.Mod(y*26, 1) > 0.5 && math.Mod(math.Floor(x*30)*0.37+math.Floor(y*26)*0.71, 1) > 0.45 {
		c = rgb(0xf4c777)
	}
	if y > 0.62 {
		c = blend(rgb(0x3b4a70), rgb(0x1d2742), (y-0.62)*2.6)
		if math.Mod(x*7.5, 1) > 0.4 && math.Mod(x*7.5, 1) < 0.6+0.1*math.Sin(y*140) {
			c = blend(c, rgb(0xf4c777), 0.35-(y-0.62)*0.8)
		}
	}
	return over(c, rgb(0x20233a), min(y-0.60, 0.64-y))
}
