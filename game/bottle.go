package game

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	BottleWidth    = 30
	BottleHeight   = 30
	BottleGravity  = 0.4
	BottleThrowVelX = 8
	BottleThrowVelY = -10
)

type Bottle struct {
	X, Y       float64
	VelX, VelY float64
	Active     bool
	Rotation   float64 // Rotation angle in radians
	Sprite     *ebiten.Image
}

func NewBottle(x, y float64, facingLeft bool, sprite *ebiten.Image) *Bottle {
	velX := float64(BottleThrowVelX)
	if facingLeft {
		velX = -BottleThrowVelX
	}

	return &Bottle{
		X:      x,
		Y:      y,
		VelX:   velX,
		VelY:   BottleThrowVelY,
		Active: true,
		Sprite: sprite,
	}
}

func (b *Bottle) Update(levelHeight float64, platforms []*Platform) {
	if !b.Active {
		return
	}

	// Apply gravity
	b.VelY += BottleGravity

	// Move
	b.X += b.VelX
	b.Y += b.VelY

	// Rotate bottle as it flies (visual effect)
	if b.VelX > 0 {
		b.Rotation += 0.15
	} else {
		b.Rotation -= 0.15
	}

	// Check collision with platforms/walls
	for _, plat := range platforms {
		if b.collidesWithPlatform(plat) {
			b.Active = false
			return
		}
	}

	// Deactivate if fallen off screen
	if b.Y > levelHeight+100 {
		b.Active = false
	}
}

func (b *Bottle) collidesWithPlatform(plat *Platform) bool {
	bx, by, bw, bh := b.GetHitbox()

	return bx < plat.X+plat.Width &&
		bx+bw > plat.X &&
		by < plat.Y+plat.Height &&
		by+bh > plat.Y
}

func (b *Bottle) GetHitbox() (x, y, w, h float64) {
	return b.X, b.Y, BottleWidth, BottleHeight
}

func (b *Bottle) CollidesWithEnemy(enemy *Enemy) bool {
	if !b.Active || !enemy.IsActive {
		return false
	}

	ex, ey, ew, eh := enemy.GetHitbox()
	bx, by, bw, bh := b.GetHitbox()

	return bx < ex+ew &&
		bx+bw > ex &&
		by < ey+eh &&
		by+bh > ey
}

func (b *Bottle) Draw(screen *ebiten.Image, cameraX float64) {
	if !b.Active || b.Sprite == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}

	bounds := b.Sprite.Bounds()
	spriteW := float64(bounds.Dx())
	spriteH := float64(bounds.Dy())

	// Scale down the huge sprite to bottle size
	scaleX := BottleWidth / spriteW
	scaleY := BottleHeight / spriteH

	// Rotate around center
	op.GeoM.Translate(-spriteW/2, -spriteH/2)
	op.GeoM.Rotate(b.Rotation)
	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Translate(b.X-cameraX+BottleWidth/2, b.Y+BottleHeight/2)

	screen.DrawImage(b.Sprite, op)
}
