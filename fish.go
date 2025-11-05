package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Fish struct {
	x          float64
	y          float64
	width      float64
	height     float64
	fishbowl   *Fishbowl
	speed      float64
	direction  float64
	swimOffset float64
	caught     bool
	isLuvFish  bool
	idleImage  *ebiten.Image
	idleImageRight *ebiten.Image
	swimImages []*ebiten.Image
	swimImagesRight []*ebiten.Image
	swimFrame  int
	swimFrameTimer int
}

func NewFish(x, y float64, fishbowl *Fishbowl, isLuvFish bool) *Fish {
	fish := &Fish{
		x:          x,
		y:          y,
		width:      32,
		height:    24,
		fishbowl:   fishbowl,
		speed:      rand.Float64()*2 + 1,
		direction:  float64(rand.Intn(2)*2 - 1),
		swimOffset: rand.Float64() * math.Pi * 2,
		caught:     false,
		isLuvFish:  isLuvFish,
		swimFrame:  0,
		swimFrameTimer: 0,
	}
	
	if isLuvFish {
		idleImg, _, err := ebitenutil.NewImageFromFile("fish/FishLuvIdle.png")
		if err != nil {
			log.Fatal("Failed to load FishLuvIdle.png:", err)
		}
		fish.idleImage = idleImg
		
		idleImgRight, _, err := ebitenutil.NewImageFromFile("fish/FishLuvIdleRight.png")
		if err != nil {
			log.Fatal("Failed to load FishLuvIdleRight.png:", err)
		}
		fish.idleImageRight = idleImgRight
		
		swimImages := make([]*ebiten.Image, 3)
		for i := 0; i < 3; i++ {
			filename := fmt.Sprintf("fish/FishLuvSwim%d.png", i+1)
			swimImg, _, err := ebitenutil.NewImageFromFile(filename)
			if err != nil {
				log.Fatal("Failed to load swim image ", filename, ":", err)
			}
			swimImages[i] = swimImg
		}
		fish.swimImages = swimImages
		
		swimImagesRight := make([]*ebiten.Image, 3)
		for i := 0; i < 3; i++ {
			filename := fmt.Sprintf("fish/FishLuvSwim%dRight.png", i+1)
			swimImg, _, err := ebitenutil.NewImageFromFile(filename)
			if err != nil {
				log.Fatal("Failed to load right swim image ", filename, ":", err)
			}
			swimImagesRight[i] = swimImg
		}
		fish.swimImagesRight = swimImagesRight
		
		bounds := idleImg.Bounds()
		fish.width = float64(bounds.Dx())
		fish.height = float64(bounds.Dy())
	}
	
	return fish
}

func (f *Fish) Update() {
	if f.caught {
		return
	}

	if f.isLuvFish {
		f.swimFrameTimer++
		if f.swimFrameTimer >= 8 {
			f.swimFrameTimer = 0
			f.swimFrame++
			if f.swimFrame > 3 {
				f.swimFrame = 1
			}
		}
	}

	f.x += f.speed * f.direction
	ticks := float64(time.Since(startTime).Milliseconds())
	f.y += math.Sin(f.swimOffset+ticks/500) * 0.5

	if f.x <= f.fishbowl.waterAreaX || f.x+f.width >= f.fishbowl.waterAreaX+f.fishbowl.waterAreaWidth {
		f.direction *= -1
	}

	f.x = math.Max(f.fishbowl.waterAreaX, math.Min(f.x, f.fishbowl.waterAreaX+f.fishbowl.waterAreaWidth-f.width))
	f.y = math.Max(f.fishbowl.waterAreaY, math.Min(f.y, f.fishbowl.waterAreaY+f.fishbowl.waterAreaHeight-f.height))

	f.swimOffset += 0.02
}

func (f *Fish) Draw(screen *ebiten.Image) {
	if f.caught {
		return
	}

	if f.isLuvFish && f.idleImage != nil {
		var imgToDraw *ebiten.Image
		isMovingRight := f.direction > 0
		
		if f.swimFrame > 0 && f.swimFrame <= 3 {
			if isMovingRight {
				imgToDraw = f.swimImagesRight[f.swimFrame-1]
			} else {
				imgToDraw = f.swimImages[f.swimFrame-1]
			}
		} else {
			if isMovingRight {
				imgToDraw = f.idleImageRight
			} else {
				imgToDraw = f.idleImage
			}
		}
		
		if imgToDraw != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterNearest
			op.GeoM.Translate(f.x, f.y)
			screen.DrawImage(imgToDraw, op)
		}
	} else {
		drawRect(screen, f.x, f.y+4, 24, 16, colorRed)
		drawRect(screen, f.x+24, f.y+4, 8, 16, colorRed)
		vector.DrawFilledCircle(screen, float32(f.x+6), float32(f.y+10), 2, colorBlack, true)
	}
}

func (f *Fish) GetRect() (x, y, w, h float64) {
	return f.x, f.y, f.width, f.height
}

