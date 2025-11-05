package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Fishbowl struct {
	x      float64
	y      float64
	width  float64
	height float64
	fish   []*Fish
	image  *ebiten.Image
	waterAreaX      float64
	waterAreaY      float64
	waterAreaWidth  float64
	waterAreaHeight float64
	topCollisionY   float64
	showCollision   bool
}

func NewFishbowl(x, y float64) *Fishbowl {
	img, _, err := ebitenutil.NewImageFromFile("FishBowl1.png")
	if err != nil {
		log.Fatal("Failed to load fishbowl image:", err)
	}
	
	fb := &Fishbowl{
		x:      x - 20,
		y:      y,
		width:  480.0,
		height: 550.0,
		fish:   make([]*Fish, 0),
		image:  img,
		waterAreaX:      x - 3 + 20,
		waterAreaY:      y + 290,
		waterAreaWidth:  445.0 - 40,
		waterAreaHeight: 225.0 - 60,
		topCollisionY:   y + 290,
		showCollision:   false,
	}
	
	fb.SpawnFish()
	return fb
}

func (fb *Fishbowl) SpawnFish() {
	numFish := rand.Intn(3) + 3
	luvFishIndex := rand.Intn(numFish)
	
	for i := 0; i < numFish; i++ {
		fishX := fb.waterAreaX + float64(rand.Intn(int(fb.waterAreaWidth-50))+20)
		fishY := fb.waterAreaY + float64(rand.Intn(int(fb.waterAreaHeight-40))+20)
		isLuvFish := (i == luvFishIndex)
		fb.fish = append(fb.fish, NewFish(fishX, fishY, fb, isLuvFish))
	}
}

func (fb *Fishbowl) Update() {
	for i := len(fb.fish) - 1; i >= 0; i-- {
		fish := fb.fish[i]
		if !fish.caught {
			fish.Update()
		}
	}
}

func (fb *Fishbowl) Draw(screen *ebiten.Image, castBarImg *ebiten.Image) {
	if castBarImg != nil {
		originalWidth := float64(castBarImg.Bounds().Dx())
		originalHeight := float64(castBarImg.Bounds().Dy())
		
		scale := 3.0
		barWidth := originalWidth * scale
		barHeight := originalHeight * scale
		barX := fb.waterAreaX + (fb.waterAreaWidth - barWidth) / 2
		barY := fb.topCollisionY - barHeight - 10
		
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(barX, barY)
		screen.DrawImage(castBarImg, op)
	}
	
	if fb.image != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		bounds := fb.image.Bounds()
		imgWidth := float64(bounds.Dx())
		imgHeight := float64(bounds.Dy())
		scaleX := fb.width / imgWidth
		scaleY := fb.height / imgHeight
		op.GeoM.Scale(scaleX, scaleY)
		op.GeoM.Translate(fb.x, fb.y)
		screen.DrawImage(fb.image, op)
	}

	for _, fish := range fb.fish {
		fish.Draw(screen)
	}

	if fb.showCollision {
		vector.StrokeRect(screen, float32(fb.waterAreaX), float32(fb.waterAreaY), 
			float32(fb.waterAreaWidth), float32(fb.waterAreaHeight), 2, color.Black, true)
		vector.StrokeLine(screen, float32(fb.waterAreaX), float32(fb.topCollisionY),
			float32(fb.waterAreaX+fb.waterAreaWidth), float32(fb.topCollisionY), 3, color.Black, true)
	}
}

func (fb *Fishbowl) CheckHookCollision(hookX, hookY float64) *Fish {
	hookRadius := 5.0
	for i, fish := range fb.fish {
		if !fish.caught {
			fishCenterX := fish.x + fish.width/2
			fishCenterY := fish.y + fish.height/2
			if math.Abs(hookX-fishCenterX) < fish.width/2+hookRadius &&
				math.Abs(hookY-fishCenterY) < fish.height/2+hookRadius {
				fish.caught = true
				fb.fish = append(fb.fish[:i], fb.fish[i+1:]...)
				return fish
			}
		}
	}
	return nil
}

func (fb *Fishbowl) FishCount() int {
	count := 0
	for _, fish := range fb.fish {
		if !fish.caught {
			count++
		}
	}
	return count
}

