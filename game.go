package main

import (
	"fmt"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct {
	cat          *Cat
	fishbowl     *Fishbowl
	score        int
	spacePressed bool
	backgroundImage *ebiten.Image
	cKeyPressed  bool
	rKeyPressed  bool
}

func NewGame() *Game {
	sampleRate := 44100
	audioContext = audio.NewContext(sampleRate)
	
	loadSoundEffect("sounds/FishingThrow.mp3", &soundCastRelease)
	loadSoundEffect("sounds/Fishing Splash.mp3", &soundHitWater)
	loadSoundEffect("sounds/FishingReel.mp3", &soundReeling)
	loadSoundEffect("sounds/CatCatchMeow.mp3", &soundCatMeow)
	
	if soundReeling != nil {
		soundReeling.SetVolume(0.7)
	}
	
	loadBackgroundMusic("sounds/BackgroundMusic.mp3", &soundBackground)
	if soundBackground != nil {
		soundBackground.SetVolume(0.3)
		soundBackground.Play()
	}
	
	backgroundImg, _, err := ebitenutil.NewImageFromFile("BackgroundWindow.png")
	if err != nil {
		log.Fatal("Failed to load background image:", err)
	}
	
	return &Game{
		cat:      NewCat(catX, catY),
		fishbowl: NewFishbowl(screenWidth-450, screenHeight-483),
		score:    0,
		backgroundImage: backgroundImg,
	}
}

func (g *Game) Reset() {
	g.cat = NewCat(catX, catY)
	g.fishbowl = NewFishbowl(screenWidth-450, screenHeight-483)
	g.score = 0
	g.spacePressed = false
	g.cKeyPressed = false
	g.rKeyPressed = false
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		if !g.rKeyPressed {
			g.Reset()
			g.rKeyPressed = true
		}
	} else {
		g.rKeyPressed = false
	}
	
	if ebiten.IsKeyPressed(ebiten.KeyC) {
		if !g.cKeyPressed {
			g.fishbowl.showCollision = !g.fishbowl.showCollision
			g.cKeyPressed = true
		}
	} else {
		g.cKeyPressed = false
	}
	
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		if !g.cat.charging && g.cat.hookLength == 0 && g.cat.castBarFrame == 0 {
			g.cat.charging = true
			g.cat.chargePower = 0.0
			g.cat.chargeTime = 0
			g.cat.castBarFrame = 0
			g.cat.castBarFrameTimer = 0
		}
		
		if g.cat.charging {
			g.cat.chargeTime++
			g.cat.chargePower = float64(g.cat.chargeTime) / float64(g.cat.maxChargeTime)
			if g.cat.chargePower > 1.0 {
				g.cat.chargePower = 1.0
			}
		}
	} else {
		if g.cat.castBarFrame >= 8 {
			g.cat.castBarFrame = 0
			g.cat.castBarFrameTimer = 0
		}
		if g.cat.charging {
			g.cat.charging = false
			g.cat.chargeTime = 0
			g.cat.isCasting = true
			g.cat.castFrame = 1
			g.cat.castFrameTimer = 0
			g.cat.castAnimationComplete = false
			if soundCastRelease != nil {
				soundCastRelease.Rewind()
				soundCastRelease.Play()
			}
		}
		
		if g.cat.castAnimationComplete && g.cat.hookTargetX == 0 {
			g.cat.hookTargetX = g.fishbowl.waterAreaX + (g.fishbowl.waterAreaWidth * g.cat.chargePower)
			g.cat.hookTargetY = g.fishbowl.topCollisionY
			g.cat.castAnimationComplete = false
		}
		
		if g.cat.hookTargetX > 0 && g.cat.hookTargetY > 0 && !g.cat.hookAtBowl {
			poleStartX := g.cat.x + g.cat.width*hookStartXPercent + hookStartXOffset
			poleStartY := g.cat.y + g.cat.height*hookStartYPercent + hookStartYOffset
			
			dx := g.cat.hookTargetX - poleStartX
			dy := g.cat.hookTargetY - poleStartY
			distanceToTarget := math.Sqrt(dx*dx + dy*dy)
			
			angle := math.Atan2(dy, dx)
			g.cat.hookAngle = angle
			
			g.cat.hookLength += g.cat.hookSpeed
			
			if g.cat.hookLength >= distanceToTarget {
				g.cat.hookLength = distanceToTarget
				g.cat.hookAtBowl = true
				g.cat.hookDepth = 0.0
				if soundHitWater != nil {
					soundHitWater.Rewind()
					soundHitWater.Play()
				}
			}
		} else if g.cat.hookAtBowl {
			depthSpeed := 3.0
			
			reelingKeysPressed := false
			
			if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
				if g.cat.hookDepth > 0 {
					g.cat.hookDepth -= depthSpeed
					if g.cat.hookDepth < 0 {
						g.cat.hookDepth = 0
					}
					reelingKeysPressed = true
				}
			}
			
			if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
				maxDepth := g.fishbowl.waterAreaHeight
				if g.cat.hookDepth < maxDepth {
					g.cat.hookDepth += depthSpeed
					if g.cat.hookDepth > maxDepth {
						g.cat.hookDepth = maxDepth
					}
					reelingKeysPressed = true
				}
			}
			
			if reelingKeysPressed {
				if soundReeling != nil && !reelingSoundPlaying {
					soundReeling.Rewind()
					soundReeling.Play()
					reelingSoundPlaying = true
				}
			} else {
				if soundReeling != nil && reelingSoundPlaying {
					soundReeling.Pause()
					reelingSoundPlaying = false
				}
			}
		} else {
			if g.cat.hookLength > 0 {
				g.cat.hookLength -= 5
				if g.cat.hookLength < 0 {
					g.cat.hookLength = 0
					g.cat.hookAngle = math.Pi / 2
					g.cat.chargePower = 0.0
					g.cat.hookAtBowl = false
					g.cat.hookDepth = 0.0
				}
			}
		}
	}

	g.cat.Update()

	caughtFish := g.cat.UpdateHook(g.fishbowl)
	if caughtFish != nil {
		g.score += 10
		if soundHitWater != nil {
			soundHitWater.Rewind()
			soundHitWater.Play()
		}
	}

	g.fishbowl.Update()

	if g.fishbowl.FishCount() == 0 {
		g.fishbowl.SpawnFish()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.backgroundImage != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		bounds := g.backgroundImage.Bounds()
		imgWidth := float64(bounds.Dx())
		imgHeight := float64(bounds.Dy())
		scaleX := float64(screenWidth) / imgWidth
		scaleY := float64(screenHeight) / imgHeight
		scale := scaleX
		if scaleY > scaleX {
			scale = scaleY
		}
		scale *= 1.1
		op.GeoM.Scale(scale, scale)
		scaledWidth := imgWidth * scale
		scaledHeight := imgHeight * scale
		op.GeoM.Translate((screenWidth - scaledWidth) / 2, (screenHeight - scaledHeight) / 2 - 50)
		screen.DrawImage(g.backgroundImage, op)
	} else {
		screen.Fill(colorSkyBlue)
	}

	var castBarImg *ebiten.Image
	if g.cat.charging && g.cat.castBarFrame > 0 && g.cat.castBarFrame <= 8 {
		castBarImg = g.cat.castBarImages[g.cat.castBarFrame-1]
	}
	
	g.fishbowl.Draw(screen, castBarImg)
	g.cat.Draw(screen, g.fishbowl)

	scoreText := fmt.Sprintf("Score: %d", g.score)
	ebitenutil.DebugPrintAt(screen, scoreText, 10, 10)

	ebitenutil.DebugPrintAt(screen, "Press R to reset game | Press C to toggle collision view", 10, 50)
	
	if !g.cat.charging && g.cat.hookAtBowl {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Hook depth: %.0f", g.cat.hookDepth), 10, 70)
		ebitenutil.DebugPrintAt(screen, "W/Up Arrow: Come up | S/Down Arrow: Go deeper", 10, 90)
	} else {
		ebitenutil.DebugPrintAt(screen, "Hold SPACE to charge and launch hook", 10, 70)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

