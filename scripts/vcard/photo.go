// Photo de la vCard (static/glads.vcf) : icône 512 px du site, coins
// transparents remplis par le dégradé prolongé, réduite à 256 px (moyenne 2x2), JPEG.
package main

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(f)
	if err != nil {
		panic(err)
	}
	q, _ := strconv.Atoi(os.Args[3])
	b := src.Bounds()
	n := b.Dx()
	at := func(x, y int) (float64, float64, float64, float64) {
		r, g, bl, a := src.At(x, y).RGBA()
		return float64(r), float64(g), float64(bl), float64(a)
	}
	// Dégradé diagonal : deux points opaques sur la diagonale, interpolation linéaire en t=(x+y)/(2n).
	x0, x1 := 40, n-41
	r0, g0, b0, _ := at(x0, x0)
	r1, g1, b1, _ := at(x1, x1)
	t0, t1 := float64(2*x0)/float64(2*n), float64(2*x1)/float64(2*n)
	lerp := func(v0, v1, t float64) float64 { return v0 + (v1-v0)*(t-t0)/(t1-t0) }
	full := make([][3]float64, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			r, g, bl, a := at(x, y)
			t := float64(x+y) / float64(2*n)
			k := 1 - a/65535
			// RGBA() est prémultiplié : c = c_prem + (1-a)*fond
			full[y*n+x] = [3]float64{r + k*lerp(r0, r1, t), g + k*lerp(g0, g1, t), bl + k*lerp(b0, b1, t)}
		}
	}
	m := n / 2
	dst := image.NewRGBA(image.Rect(0, 0, m, m))
	clamp := func(v float64) uint8 {
		v = v / 4 / 257
		if v < 0 {
			v = 0
		}
		if v > 255 {
			v = 255
		}
		return uint8(v + 0.5)
	}
	for y := 0; y < m; y++ {
		for x := 0; x < m; x++ {
			var s [3]float64
			for _, p := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				c := full[(2*y+p[1])*n+2*x+p[0]]
				s[0] += c[0]
				s[1] += c[1]
				s[2] += c[2]
			}
			dst.Set(x, y, color.RGBA{clamp(s[0]), clamp(s[1]), clamp(s[2]), 255})
		}
	}
	o, err := os.Create(os.Args[2])
	if err != nil {
		panic(err)
	}
	if err := jpeg.Encode(o, dst, &jpeg.Options{Quality: q}); err != nil {
		panic(err)
	}
	if err := o.Close(); err != nil {
		panic(err)
	}
}
