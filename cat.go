package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Cat struct {
	x            float64
	y            float64
	width        float64
	height       float64
	hookLength   float64
	hookAngle    float64
	hookOffsetY  float64
	hooking      bool
	reeling      bool
	charging     bool
	chargePower  float64
	chargeTime   int
	maxChargeTime int
	hookTargetX  float64
	hookTargetY  float64
	hookSpeed    float64
	hookAtBowl   bool
	hookDepth    float64
	image        *ebiten.Image
	hookImage    *ebiten.Image
	blinkImages  []*ebiten.Image
	tailImages   []*ebiten.Image
	castImages   []*ebiten.Image
	sniffleImage  *ebiten.Image
	tasteImages  []*ebiten.Image
	isBlinking   bool
	blinkFrame   int
	blinkTimer   int
	blinkFrameTimer int
	isSniffling  bool
	sniffleTimer int
	sniffleFrameTimer int
	isTasting    bool
	tasteFrame   int
	tasteFrameTimer int
	tasteDirection int
	isWagging    bool
	tailFrame    int
	tailTimer    int
	tailFrameTimer int
	tailDirection int
	castFrame    int
	castFrameTimer int
	isCasting    bool
	castAnimationComplete bool
	castBarImages []*ebiten.Image
	castBarFrame  int
	castBarFrameTimer int
	scaleX       float64
	scaleY        float64
}

func NewCat(x, y float64) *Cat {
	img, _, err := ebitenutil.NewImageFromFile("cat/FishingCatIdle.png")
	if err != nil {
		log.Fatal("Failed to load cat image:", err)
	}
	
	blinkImages := make([]*ebiten.Image, 3)
	for i := 0; i < 3; i++ {
		filename := fmt.Sprintf("cat/CatBlink%d.png", i+1)
		blinkImg, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal("Failed to load blink image ", filename, ":", err)
		}
		blinkImages[i] = blinkImg
	}
	
	tailImages := make([]*ebiten.Image, 3)
	for i := 0; i < 3; i++ {
		filename := fmt.Sprintf("cat/CatTail%d.png", i+1)
		tailImg, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal("Failed to load tail image ", filename, ":", err)
		}
		tailImages[i] = tailImg
	}
	
	castImages := make([]*ebiten.Image, 4)
	for i := 0; i < 4; i++ {
		filename := fmt.Sprintf("cat/CatCast%d.png", i+1)
		castImg, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal("Failed to load cast image ", filename, ":", err)
		}
		castImages[i] = castImg
	}
	
	castBarImages := make([]*ebiten.Image, 8)
	for i := 0; i < 8; i++ {
		filename := fmt.Sprintf("castbar/CastBar%d.png", i+1)
		castBarImg, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal("Failed to load cast bar image ", filename, ":", err)
		}
		castBarImages[i] = castBarImg
	}
	
	sniffleImg, _, err := ebitenutil.NewImageFromFile("cat/CatSniffle.png")
	if err != nil {
		log.Fatal("Failed to load sniffle image:", err)
	}
	
	tasteImages := make([]*ebiten.Image, 2)
	for i := 0; i < 2; i++ {
		filename := fmt.Sprintf("cat/CatTaste%d.png", i+1)
		tasteImg, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal("Failed to load taste image ", filename, ":", err)
		}
		tasteImages[i] = tasteImg
	}
	
	hookImg, _, err := ebitenutil.NewImageFromFile("HookImage.png")
	if err != nil {
		log.Fatal("Failed to load hook image:", err)
	}
	
	bounds := img.Bounds()
	originalWidth := float64(bounds.Dx())
	originalHeight := float64(bounds.Dy())
	
	initialBlinkTimer := rand.Intn(300) + 180
	initialTailTimer := rand.Intn(480) + 240
	initialSniffleTimer := rand.Intn(400) + 200
	
	cat := &Cat{
		x:              x,
		y:              y,
		width:          originalWidth * catScaleX,
		height:         originalHeight * catScaleY,
		hookLength:     0.0,
		hookAngle:      math.Pi / 2,
		hookOffsetY:    0.0,
		charging:       false,
		chargePower:    0.0,
		chargeTime:     0,
		maxChargeTime:  120,
		hookTargetX:    0.0,
		hookTargetY:    0.0,
		hookSpeed:      8.0,
		hookAtBowl:     false,
		hookDepth:      0.0,
		hooking:        false,
		reeling:        false,
		image:          img,
		hookImage:      hookImg,
		blinkImages:    blinkImages,
		tailImages:     tailImages,
		castImages:     castImages,
		sniffleImage:   sniffleImg,
		tasteImages:    tasteImages,
		isBlinking:     false,
		blinkFrame:     0,
		blinkTimer:     initialBlinkTimer,
		blinkFrameTimer: 0,
		isWagging:      false,
		tailFrame:      0,
		tailTimer:      initialTailTimer,
		tailFrameTimer: 0,
		tailDirection:  1,
		isSniffling:    false,
		sniffleTimer:   initialSniffleTimer,
		sniffleFrameTimer: 0,
		isTasting:      false,
		tasteFrame:     0,
		tasteFrameTimer: 0,
		tasteDirection: 1,
		castFrame:      0,
		castFrameTimer: 0,
		isCasting:     false,
		castAnimationComplete: false,
		castBarImages:  castBarImages,
		castBarFrame:   0,
		castBarFrameTimer: 0,
		scaleX:         catScaleX,
		scaleY:         catScaleY,
	}
	
	fmt.Printf("Cat created at (%.0f, %.0f) with scale: %.2fx%.2f, size: %.0fx%.0f\n", 
		cat.x, cat.y, cat.scaleX, cat.scaleY, cat.width, cat.height)
	
	return cat
}

func (c *Cat) Update() {
	if c.isBlinking {
		c.blinkFrameTimer++
		if c.blinkFrameTimer >= 3 {
			c.blinkFrameTimer = 0
			c.blinkFrame++
			if c.blinkFrame > 3 {
				c.blinkFrame = 0
				c.isBlinking = false
				c.blinkTimer = rand.Intn(300) + 180
			}
		}
	} else {
		c.blinkTimer--
		if c.blinkTimer <= 0 {
			c.isBlinking = true
			c.blinkFrame = 1
			c.blinkFrameTimer = 0
		}
	}
	
	if c.isWagging {
		c.tailFrameTimer++
		if c.tailFrameTimer >= 6 {
			c.tailFrameTimer = 0
			if c.tailDirection == 1 {
				c.tailFrame++
				if c.tailFrame > 3 {
					c.tailFrame = 2
					c.tailDirection = -1
				}
			} else {
				c.tailFrame--
				if c.tailFrame < 1 {
					c.tailFrame = 0
					c.isWagging = false
					c.tailTimer = rand.Intn(480) + 240
					c.tailFrameTimer = 0
					c.tailDirection = 1
				}
			}
		}
	} else {
		c.tailTimer--
		if c.tailTimer <= 0 {
			c.isWagging = true
			c.tailFrame = 1
			c.tailFrameTimer = 0
			c.tailDirection = 1
		}
	}
	
	if c.isSniffling {
		c.sniffleFrameTimer++
		if c.sniffleFrameTimer >= 15 {
			c.sniffleFrameTimer = 0
			c.isSniffling = false
			c.sniffleTimer = rand.Intn(400) + 200
		}
	} else {
		c.sniffleTimer--
		if c.sniffleTimer <= 0 {
			c.isSniffling = true
			c.sniffleFrameTimer = 0
		}
	}
	
	if c.isTasting {
		c.tasteFrameTimer++
		if c.tasteFrameTimer >= 10 {
			c.tasteFrameTimer = 0
			if c.tasteDirection == 1 {
				c.tasteFrame++
				if c.tasteFrame >= 2 {
					c.tasteFrame = 2
					c.tasteDirection = -1
				}
			} else {
				c.tasteFrame--
				if c.tasteFrame <= 1 {
					c.tasteFrame = 0
					c.isTasting = false
					c.tasteDirection = 1
				}
			}
		}
	}
	
	if c.isCasting {
		c.castFrameTimer++
		if c.castFrameTimer >= 10 {
			c.castFrameTimer = 0
			c.castFrame++
			if c.castFrame > 4 {
				c.castFrame = 0
				c.isCasting = false
				c.castAnimationComplete = true
			}
		}
	} else {
		if c.castFrame > 0 {
			c.castFrame = 0
			c.castFrameTimer = 0
		}
	}
	
	if c.charging {
		c.castBarFrameTimer++
		if c.castBarFrameTimer >= 15 {
			c.castBarFrameTimer = 0
			c.castBarFrame++
			if c.castBarFrame >= 8 {
				c.charging = false
				c.chargePower = 0.0
				c.chargeTime = 0
				c.castBarFrame = 0
				c.castBarFrameTimer = 0
			}
		}
	} else {
		if c.castBarFrame > 0 {
			c.castBarFrame = 0
			c.castBarFrameTimer = 0
		}
	}
}

func (c *Cat) Draw(screen *ebiten.Image, fishbowl *Fishbowl) {
	var imgToDraw *ebiten.Image
	if c.isCasting && c.castFrame > 0 && c.castFrame <= 4 {
		imgToDraw = c.castImages[c.castFrame-1]
	} else if c.isTasting && c.tasteFrame > 0 && c.tasteFrame <= 2 {
		imgToDraw = c.tasteImages[c.tasteFrame-1]
	} else if c.isBlinking && c.blinkFrame > 0 && c.blinkFrame <= 3 {
		imgToDraw = c.blinkImages[c.blinkFrame-1]
	} else if c.isWagging && c.tailFrame > 0 && c.tailFrame <= 3 {
		imgToDraw = c.tailImages[c.tailFrame-1]
	} else if c.isSniffling {
		imgToDraw = c.sniffleImage
	} else {
		imgToDraw = c.image
	}
	
	if imgToDraw != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(c.scaleX, c.scaleY)
		op.GeoM.Translate(c.x, c.y)
		screen.DrawImage(imgToDraw, op)
	}

	poleStartX := c.x + c.width*hookStartXPercent + hookStartXOffset
	poleStartY := c.y + c.height*hookStartYPercent + hookStartYOffset
	
	if c.charging {
		landingX := fishbowl.waterAreaX + (fishbowl.waterAreaWidth * c.chargePower)
		landingY := fishbowl.topCollisionY
		
		if landingX >= fishbowl.waterAreaX && landingX <= fishbowl.waterAreaX+fishbowl.waterAreaWidth {
			vector.DrawFilledCircle(screen, float32(landingX), float32(landingY), 8, colorBlue, true)
			vector.StrokeCircle(screen, float32(landingX), float32(landingY), 8, 2, colorWhite, true)
		}
	} else if c.hookTargetX > 0 && c.hookTargetY > 0 {
		landingX := c.hookTargetX
		landingY := c.hookTargetY
		
		if landingX >= fishbowl.waterAreaX && landingX <= fishbowl.waterAreaX+fishbowl.waterAreaWidth {
			vector.DrawFilledCircle(screen, float32(landingX), float32(landingY), 8, colorBlue, true)
			vector.StrokeCircle(screen, float32(landingX), float32(landingY), 8, 2, colorWhite, true)
		}
	}
	
	if c.hookLength > 0 {
		var actualHookEndX, actualHookEndY float64
		
		if c.hookAtBowl {
			fishbowlTopX := c.hookTargetX
			fishbowlTopY := c.hookTargetY
			hookEndX := fishbowlTopX
			hookEndY := fishbowlTopY + c.hookDepth
			
			if hookEndY < fishbowl.waterAreaY {
				hookEndY = fishbowl.waterAreaY
			}
			if hookEndY > fishbowl.waterAreaY + fishbowl.waterAreaHeight {
				hookEndY = fishbowl.waterAreaY + fishbowl.waterAreaHeight
			}
			
			vector.StrokeLine(screen, float32(poleStartX), float32(poleStartY),
				float32(fishbowlTopX), float32(fishbowlTopY), 2, colorBrown, true)
			
			vector.StrokeLine(screen, float32(fishbowlTopX), float32(fishbowlTopY),
				float32(hookEndX), float32(hookEndY), 2, colorBrown, true)
			
			actualHookEndX = hookEndX
			actualHookEndY = hookEndY
		} else {
			hookEndX := poleStartX + math.Cos(c.hookAngle) * c.hookLength
			hookEndY := poleStartY + math.Sin(c.hookAngle) * c.hookLength
			
			vector.StrokeLine(screen, float32(poleStartX), float32(poleStartY),
				float32(hookEndX), float32(hookEndY), 2, colorBrown, true)
			
		actualHookEndX = hookEndX
		actualHookEndY = hookEndY
	}
	
	if c.hookImage != nil && c.hookLength > 0 {
		hookBounds := c.hookImage.Bounds()
		hookWidth := float64(hookBounds.Dx())
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(0.5, 0.5)
		op.GeoM.Translate(actualHookEndX-hookWidth/4, actualHookEndY)
		screen.DrawImage(c.hookImage, op)
	} else if c.hookLength > 0 {
		vector.DrawFilledCircle(screen, float32(actualHookEndX), float32(actualHookEndY), 5, colorBlack, true)
	}
	}
}

func (c *Cat) SetHookLength(length float64) {
	c.hookLength = length
}

func (c *Cat) UpdateHook(fishbowl *Fishbowl) *Fish {
	if c.hookLength <= 0 || !c.hookAtBowl {
		return nil
	}
	
	hookEndX := c.hookTargetX
	hookEndY := c.hookTargetY + c.hookDepth

	caughtFish := fishbowl.CheckHookCollision(hookEndX, hookEndY)
	if caughtFish != nil {
		c.hookLength = 0
		c.hookAtBowl = false
		c.hookDepth = 0.0
		c.hookTargetX = 0
		c.hookTargetY = 0
		c.hookAngle = math.Pi / 2
		c.chargePower = 0.0
		c.castBarFrame = 0
		c.castBarFrameTimer = 0
		c.isTasting = true
		c.tasteFrame = 1
		c.tasteFrameTimer = 0
		c.tasteDirection = 1
		if soundReeling != nil && reelingSoundPlaying {
			soundReeling.Pause()
			reelingSoundPlaying = false
		}
		if soundCatMeow != nil {
			soundCatMeow.Rewind()
			soundCatMeow.Play()
		}
		return caughtFish
	}

	return nil
}

