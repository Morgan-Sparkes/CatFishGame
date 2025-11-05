package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

type Fishbowl struct {
	x      float64
	y      float64
	width  float64
	height float64
	fish   []*Fish
}

func NewFishbowl(x, y float64) *Fishbowl {
	fb := &Fishbowl{
		x:      x - 20,
		y:      y,
		width:  240,
		height: 150,
		fish:   make([]*Fish, 0),
	}
	fb.SpawnFish()
	return fb
}

func (fb *Fishbowl) SpawnFish() {
	numFish := rand.Intn(3) + 3
	luvFishIndex := rand.Intn(numFish)
	
	for i := 0; i < numFish; i++ {
		fishX := fb.x + float64(rand.Intn(int(fb.width-50))+20)
		fishY := fb.y + float64(rand.Intn(int(fb.height-40))+20)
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
		barX := fb.x + (fb.width - barWidth) / 2
		barY := fb.y - barHeight - 10
		
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(barX, barY)
		screen.DrawImage(castBarImg, op)
	}
	
	drawRect(screen, fb.x, fb.y+fb.height-30, fb.width, 40, colorDarkBlue)
	drawRect(screen, fb.x+5, fb.y+5, fb.width-10, fb.height-35, colorBlue)
	drawRect(screen, fb.x, fb.y, fb.width, 8, colorGray)
	drawRect(screen, fb.x, fb.y+fb.height-8, fb.width, 8, colorGray)
	drawRect(screen, fb.x, fb.y, 8, fb.height, colorGray)
	drawRect(screen, fb.x+fb.width-8, fb.y, 8, fb.height, colorGray)

	for _, fish := range fb.fish {
		fish.Draw(screen)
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

