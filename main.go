package main

import (
	"image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
	
	catX         = 50.0  // X cat position left
	catY         = 180.0 // Y cat position top
	catScaleX    = 10.0  // Width scale
	catScaleY    = 10.0  // Height scale
	hookStartXPercent = 0.85
	hookStartYPercent = 0.35
	hookStartXOffset = 60.0
	hookStartYOffset = -35.0
)

var (
	colorBlack     = color.RGBA{0, 0, 0, 255}
	colorWhite     = color.RGBA{255, 255, 255, 255}
	colorBlue      = color.RGBA{100, 150, 255, 255}
	colorDarkBlue  = color.RGBA{50, 100, 200, 255}
	colorOrange    = color.RGBA{255, 165, 0, 255}
	colorGray      = color.RGBA{128, 128, 128, 255}
	colorDarkGray  = color.RGBA{64, 64, 64, 255}
	colorBrown     = color.RGBA{139, 69, 19, 255}
	colorRed       = color.RGBA{255, 0, 0, 255}
	colorGreen     = color.RGBA{100, 200, 100, 255}
	colorSkyBlue   = color.RGBA{200, 220, 255, 255}
)

var startTime = time.Now()

func drawRect(screen *ebiten.Image, x, y, w, h float64, col color.Color) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), col, true)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Catfish Game - Hook the Fish!")
	ebiten.SetWindowResizable(true)

	if err := ebiten.RunGame(NewGame()); err != nil {
		panic(err)
	}
}
