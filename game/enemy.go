package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	EnemyWidth     = 80
	EnemyHeight    = 80
	EnemySpeed     = 3
	EnemyJumpForce = -10
	EnemyGravity   = 0.5
	EnemyMaxFall   = 12
	EnemyAnimSpeed = 4
)

type Enemy struct {
	X, Y           float64
	VelX, VelY     float64
	Width, Height  float64
	OnGround       bool
	FacingLeft     bool
	AnimFrame      int
	AnimTick       int
	RunningFrames  []*ebiten.Image
	IsActive       bool
	Hitbox         Hitbox
}

func NewEnemy(x, y float64, assets *Assets) *Enemy {
	return &Enemy{
		X:             x,
		Y:             y,
		Width:         EnemyWidth,
		Height:        EnemyHeight,
		FacingLeft:    true, // Start facing left (towards player spawn)
		RunningFrames: assets.ElfRunningFrames,
		IsActive:      true,
		Hitbox:        assets.EnemyHitbox,
	}
}

func (e *Enemy) Update(platforms []*Platform, playerX float64) {
	if !e.IsActive {
		return
	}

	// Determine direction towards player
	if playerX < e.X {
		e.FacingLeft = true
		e.VelX = -EnemySpeed
	} else {
		e.FacingLeft = false
		e.VelX = EnemySpeed
	}

	// Apply gravity
	e.VelY += EnemyGravity
	if e.VelY > EnemyMaxFall {
		e.VelY = EnemyMaxFall
	}

	// Check for ledge ahead and jump if needed
	if e.OnGround {
		e.checkLedgeAndJump(platforms)
	}

	// Move horizontally
	e.X += e.VelX

	// Check horizontal collisions
	for _, plat := range platforms {
		if e.collidesWith(plat) {
			// Get current hitbox offset (direction-aware)
			offsetX := e.Hitbox.OffsetX
			if e.FacingLeft {
				offsetX = e.Width - e.Hitbox.OffsetX - e.Hitbox.Width
			}
			if e.VelX > 0 {
				e.X = plat.X - offsetX - e.Hitbox.Width
			} else if e.VelX < 0 {
				e.X = plat.X + plat.Width - offsetX
			}
			// Hit a wall - try to jump over it
			if e.OnGround {
				e.VelY = EnemyJumpForce
				e.OnGround = false
			}
		}
	}

	// Move vertically
	e.Y += e.VelY

	// Check vertical collisions
	e.OnGround = false
	for _, plat := range platforms {
		if e.collidesWith(plat) {
			if e.VelY > 0 {
				e.Y = plat.Y - e.Hitbox.OffsetY - e.Hitbox.Height
				e.OnGround = true
			} else if e.VelY < 0 {
				e.Y = plat.Y + plat.Height - e.Hitbox.OffsetY
			}
			e.VelY = 0
		}
	}

	// Update animation
	e.updateAnimation()
}

func (e *Enemy) checkLedgeAndJump(platforms []*Platform) {
	// Get direction-aware hitbox
	hx, hy, hw, hh := e.GetHitbox()

	// Check if there's ground ahead in the direction we're moving
	checkX := hx
	if !e.FacingLeft {
		checkX = hx + hw
	}

	// Check a point ahead and below
	aheadX := checkX
	if e.FacingLeft {
		aheadX -= 20
	} else {
		aheadX += 20
	}
	belowY := hy + hh + 10

	// See if there's a platform at that position
	hasGroundAhead := false
	for _, plat := range platforms {
		if aheadX >= plat.X && aheadX <= plat.X+plat.Width &&
			belowY >= plat.Y && belowY <= plat.Y+plat.Height+20 {
			hasGroundAhead = true
			break
		}
	}

	// If no ground ahead, jump to try to find another platform
	if !hasGroundAhead {
		e.VelY = EnemyJumpForce
		e.OnGround = false
	}
}

func (e *Enemy) collidesWith(plat *Platform) bool {
	hx, hy, hw, hh := e.GetHitbox()

	return hx < plat.X+plat.Width &&
		hx+hw > plat.X &&
		hy < plat.Y+plat.Height &&
		hy+hh > plat.Y
}

func (e *Enemy) CollidesWithPlayer(player *Player) bool {
	if !e.IsActive || player.IsDead {
		return false
	}

	hx, hy, hw, hh := player.GetHitbox()
	ex, ey, ew, eh := e.GetHitbox()

	return hx < ex+ew &&
		hx+hw > ex &&
		hy < ey+eh &&
		hy+hh > ey
}

func (e *Enemy) updateAnimation() {
	e.AnimTick++
	if e.AnimTick >= EnemyAnimSpeed {
		e.AnimTick = 0
		if len(e.RunningFrames) > 0 {
			e.AnimFrame = (e.AnimFrame + 1) % len(e.RunningFrames)
		}
	}
}

func (e *Enemy) Draw(screen *ebiten.Image, cameraX float64, debugMode bool) {
	if !e.IsActive || len(e.RunningFrames) == 0 {
		return
	}

	sprite := e.RunningFrames[e.AnimFrame]
	if sprite == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}

	bounds := sprite.Bounds()
	spriteW := float64(bounds.Dx())
	spriteH := float64(bounds.Dy())

	scaleX := e.Width / spriteW
	scaleY := e.Height / spriteH

	if e.FacingLeft {
		op.GeoM.Scale(-scaleX, scaleY)
		op.GeoM.Translate(e.X-cameraX+e.Width, e.Y)
	} else {
		op.GeoM.Scale(scaleX, scaleY)
		op.GeoM.Translate(e.X-cameraX, e.Y)
	}

	screen.DrawImage(sprite, op)

	// Debug hitbox
	if debugMode {
		hx, hy, hw, hh := e.GetHitbox()
		x := float32(hx - cameraX)
		y := float32(hy)
		w := float32(hw)
		h := float32(hh)

		strokeWidth := float32(2)
		col := color.RGBA{255, 0, 255, 255} // Magenta for enemies

		vector.FillRect(screen, x, y, w, strokeWidth, col, false)
		vector.FillRect(screen, x, y+h-strokeWidth, w, strokeWidth, col, false)
		vector.FillRect(screen, x, y, strokeWidth, h, col, false)
		vector.FillRect(screen, x+w-strokeWidth, y, strokeWidth, h, col, false)
	}
}

func (e *Enemy) GetHitbox() (x, y, w, h float64) {
	// Mirror the hitbox offset when sprite is flipped
	offsetX := e.Hitbox.OffsetX
	if e.FacingLeft {
		// When flipped, the offset needs to be mirrored within the sprite width
		offsetX = e.Width - e.Hitbox.OffsetX - e.Hitbox.Width
	}
	return e.X + offsetX, e.Y + e.Hitbox.OffsetY, e.Hitbox.Width, e.Hitbox.Height
}
