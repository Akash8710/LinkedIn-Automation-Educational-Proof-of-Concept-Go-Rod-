package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Local random generator
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

type Point struct {
	X float64
	Y float64
}

// MoveMouse moves mouse using cubic Bézier curve
func MoveMouse(page *rod.Page, start, end Point, steps int) {
	// Control points (human-like curve)
	cp1 := Point{
		X: start.X + randFloat(-100, 100),
		Y: start.Y + randFloat(-100, 100),
	}
	cp2 := Point{
		X: end.X + randFloat(-100, 100),
		Y: end.Y + randFloat(-100, 100),
	}

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		x := cubicBezier(start.X, cp1.X, cp2.X, end.X, t)
		y := cubicBezier(start.Y, cp1.Y, cp2.Y, end.Y, t)

		page.Mouse.MoveTo(proto.Point{
			X: math.Round(x),
			Y: math.Round(y),
		})

		time.Sleep(time.Duration(5+rng.Intn(15)) * time.Millisecond)
	}
}

// cubicBezier calculates cubic Bézier interpolation
func cubicBezier(p0, p1, p2, p3, t float64) float64 {
	return math.Pow(1-t, 3)*p0 +
		3*math.Pow(1-t, 2)*t*p1 +
		3*(1-t)*math.Pow(t, 2)*p2 +
		math.Pow(t, 3)*p3
}

// randFloat returns a random float between min and max
func randFloat(min, max float64) float64 {
	return min + rng.Float64()*(max-min)
}
