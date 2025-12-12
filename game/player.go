package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// Sprite dimensions (for rendering)
	PlayerWidth  = 100
	PlayerHeight = 90

	// Hitbox dimensions (tighter than sprite)
	HitboxWidth   = 50
	HitboxHeight  = 80
	HitboxOffsetX = 25 // Offset from left edge of sprite to hitbox
	HitboxOffsetY = 10 // Offset from top edge of sprite to hitbox

	// Sprite has transparent padding at bottom, so render it lower
	SpriteRenderOffsetY = -10

	Gravity        = 0.5
	JumpForce      = -12
	JumpForceBoost = -14
	MoveSpeed      = 5
	MaxFallSpeed   = 15
	AnimationSpeed = 5 // Frames per animation frame
)

type PlayerState int

const (
	StateIdle PlayerState = iota
	StateWalking
	StateRunning
	StateJumping
	StateDying
)

type Player struct {
	X, Y         float64
	VelX, VelY   float64
	Width        float64
	Height       float64
	OnGround     bool
	FacingLeft   bool
	State        PlayerState
	AnimFrame    int
	AnimTick     int
	AnimFinished bool // For non-looping animations
	IsDead       bool
	JustJumped   bool // Set to true on frame when jump starts

	// Animation frames from assets
	IdleSprite    *ebiten.Image
	WalkingFrames []*ebiten.Image
	RunningFrames []*ebiten.Image
	JumpingFrames []*ebiten.Image
	DyingFrames   []*ebiten.Image
}

func NewPlayer(x, y float64, assets *Assets) *Player {
	return &Player{
		X:             x,
		Y:             y,
		Width:         PlayerWidth,
		Height:        PlayerHeight,
		State:         StateIdle,
		IdleSprite:    assets.PlayerIdle,
		WalkingFrames: assets.PlayerWalking,
		RunningFrames: assets.PlayerRunning,
		JumpingFrames: assets.PlayerJumping,
		DyingFrames:   assets.PlayerDying,
	}
}

func (p *Player) Update(platforms []*Platform) {
	// Clear jump flag from previous frame
	p.JustJumped = false

	// Don't update physics if dead
	if p.IsDead {
		p.updateAnimation()
		return
	}

	// Handle input
	p.handleInput()

	// Apply gravity
	p.VelY += Gravity
	if p.VelY > MaxFallSpeed {
		p.VelY = MaxFallSpeed
	}

	// Move horizontally first
	p.X += p.VelX

	// Check horizontal collisions
	for _, plat := range platforms {
		if p.collidesWith(plat) {
			if p.VelX > 0 {
				// Moving right - align hitbox right edge to platform left edge
				p.X = plat.X - HitboxOffsetX - HitboxWidth
			} else if p.VelX < 0 {
				// Moving left - align hitbox left edge to platform right edge
				p.X = plat.X + plat.Width - HitboxOffsetX
			}
			p.VelX = 0
		}
	}

	// Move vertically
	p.Y += p.VelY

	// Check vertical collisions
	wasOnGround := p.OnGround
	p.OnGround = false
	for _, plat := range platforms {
		if p.collidesWith(plat) {
			if p.VelY > 0 {
				// Falling - align hitbox bottom to platform top
				p.Y = plat.Y - HitboxOffsetY - HitboxHeight
				p.OnGround = true
			} else if p.VelY < 0 {
				// Jumping up - align hitbox top to platform bottom
				p.Y = plat.Y + plat.Height - HitboxOffsetY
			}
			p.VelY = 0
		}
	}

	// Reset jump animation when landing
	if p.OnGround && !wasOnGround && p.State == StateJumping {
		p.AnimFrame = 0
		p.AnimTick = 0
		p.AnimFinished = false
	}

	// Apply friction when on ground
	if p.OnGround {
		p.VelX *= 0.8
	}

	// Update player state based on movement
	p.updateState()

	// Update animation
	p.updateAnimation()
}

func (p *Player) handleInput() {
	movingLeft := ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA)
	movingRight := ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD)

	if movingLeft {
		p.VelX = -MoveSpeed
		p.FacingLeft = true
	} else if movingRight {
		p.VelX = MoveSpeed
		p.FacingLeft = false
	}

	// Jumping
	if p.OnGround && (ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyUp) || ebiten.IsKeyPressed(ebiten.KeyW)) {
		if p.VelX >= MoveSpeed || p.VelX <= -MoveSpeed {
			p.VelY = JumpForceBoost
		} else {
			p.VelY = JumpForce
		}
		p.OnGround = false
		p.State = StateJumping
		p.AnimFrame = 0
		p.AnimTick = 0
		p.AnimFinished = false
		p.JustJumped = true
	}
}

func (p *Player) updateState() {
	if p.IsDead {
		p.State = StateDying
		return
	}

	if !p.OnGround {
		p.State = StateJumping
		return
	}

	speed := math.Abs(p.VelX)

	if speed < 0.5 {
		if p.State != StateIdle {
			p.State = StateIdle
			p.AnimFrame = 0
			p.AnimTick = 0
		}
	} else if speed >= MoveSpeed-0.1 {
		// At max speed - running
		if p.State != StateRunning {
			p.State = StateRunning
			p.AnimFrame = 0
			p.AnimTick = 0
		}
	} else {
		// Moving but not at max speed - walking
		if p.State != StateWalking {
			p.State = StateWalking
			p.AnimFrame = 0
			p.AnimTick = 0
		}
	}
}

func (p *Player) updateAnimation() {
	p.AnimTick++

	if p.AnimTick >= AnimationSpeed {
		p.AnimTick = 0

		var frameCount int
		loop := true

		switch p.State {
		case StateIdle:
			frameCount = 1 // Idle is single frame
		case StateWalking:
			frameCount = len(p.WalkingFrames)
		case StateRunning:
			frameCount = len(p.RunningFrames)
		case StateJumping:
			frameCount = len(p.JumpingFrames)
			loop = false // Don't loop jump animation
		case StateDying:
			frameCount = len(p.DyingFrames)
			loop = false // Don't loop death animation
		}

		if frameCount > 0 {
			if loop {
				p.AnimFrame = (p.AnimFrame + 1) % frameCount
			} else {
				if p.AnimFrame < frameCount-1 {
					p.AnimFrame++
				} else {
					p.AnimFinished = true
				}
			}
		}
	}
}

func (p *Player) Die() {
	if !p.IsDead {
		p.IsDead = true
		p.State = StateDying
		p.AnimFrame = 0
		p.AnimTick = 0
		p.AnimFinished = false
		p.VelX = 0
		p.VelY = 0
	}
}

func (p *Player) IsDeathAnimationFinished() bool {
	return p.IsDead && p.AnimFinished
}

func (p *Player) collidesWith(plat *Platform) bool {
	// Use hitbox for collision detection
	hx := p.X + HitboxOffsetX
	hy := p.Y + HitboxOffsetY

	return hx < plat.X+plat.Width &&
		hx+HitboxWidth > plat.X &&
		hy < plat.Y+plat.Height &&
		hy+HitboxHeight > plat.Y
}

func (p *Player) getCurrentSprite() *ebiten.Image {
	switch p.State {
	case StateIdle:
		return p.IdleSprite
	case StateWalking:
		if len(p.WalkingFrames) > 0 && p.AnimFrame < len(p.WalkingFrames) {
			return p.WalkingFrames[p.AnimFrame]
		}
	case StateRunning:
		if len(p.RunningFrames) > 0 && p.AnimFrame < len(p.RunningFrames) {
			return p.RunningFrames[p.AnimFrame]
		}
	case StateJumping:
		if len(p.JumpingFrames) > 0 && p.AnimFrame < len(p.JumpingFrames) {
			return p.JumpingFrames[p.AnimFrame]
		}
	case StateDying:
		if len(p.DyingFrames) > 0 && p.AnimFrame < len(p.DyingFrames) {
			return p.DyingFrames[p.AnimFrame]
		}
	}
	return p.IdleSprite
}

func (p *Player) Draw(screen *ebiten.Image, cameraX float64, debugMode bool) {
	sprite := p.getCurrentSprite()
	if sprite == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}

	bounds := sprite.Bounds()
	spriteW := float64(bounds.Dx())
	spriteH := float64(bounds.Dy())

	// Scale to player size
	scaleX := p.Width / (spriteW)
	scaleY := p.Height / spriteH

	// Flip if facing left
	// Apply SpriteRenderOffsetY to compensate for transparent padding in sprite
	if p.FacingLeft {
		op.GeoM.Scale(-scaleX, scaleY)
		op.GeoM.Translate(p.X-cameraX+p.Width, p.Y-SpriteRenderOffsetY)
	} else {
		op.GeoM.Scale(scaleX, scaleY)
		op.GeoM.Translate(p.X-cameraX, p.Y-SpriteRenderOffsetY)
	}

	screen.DrawImage(sprite, op)

	// Draw collision box in debug mode
	if debugMode {
		// Draw the actual hitbox, not the sprite bounds
		x := float32(p.X + HitboxOffsetX - cameraX)
		y := float32(p.Y + HitboxOffsetY)
		w := float32(HitboxWidth)
		h := float32(HitboxHeight)

		// Draw green rectangle outline for player hitbox
		strokeWidth := float32(2)
		col := color.RGBA{0, 255, 0, 255}

		// Top
		vector.FillRect(screen, x, y, w, strokeWidth, col, false)
		// Bottom
		vector.FillRect(screen, x, y+h-strokeWidth, w, strokeWidth, col, false)
		// Left
		vector.FillRect(screen, x, y, strokeWidth, h, col, false)
		// Right
		vector.FillRect(screen, x+w-strokeWidth, y, strokeWidth, h, col, false)
	}
}

func (p *Player) GetBounds() (x, y, w, h float64) {
	return p.X, p.Y, p.Width, p.Height
}

// GetHitbox returns the collision box (tighter than sprite bounds)
func (p *Player) GetHitbox() (x, y, w, h float64) {
	return p.X + HitboxOffsetX, p.Y + HitboxOffsetY, HitboxWidth, HitboxHeight
}
