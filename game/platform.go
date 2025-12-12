package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const TileSize = 70

type Platform struct {
	X, Y          float64
	Width, Height float64
	Tiles         []*Tile // Visual tiles that make up this platform
	Name          string
}

type Tile struct {
	X, Y   float64
	Name   string
	Sprite *ebiten.Image
}

// NewPlatformFromTiles creates a platform with proper collision box and visual tiles
// Uses tundraHalf tiles which are half height (35px instead of 70px)
func NewPlatformFromTiles(x, y float64, tileCount int, assets *Assets, name string) *Platform {
	halfHeight := float64(TileSize / 2)
	p := &Platform{
		X:      x,
		Y:      y,
		Width:  float64(tileCount * TileSize),
		Height: halfHeight,
		Tiles:  make([]*Tile, 0),
		Name:   name,
	}

	// Build tiles: left, middle(s), right
	for i := 0; i < tileCount; i++ {
		var sprite *ebiten.Image
		var name string
		tileX := x + float64(i*TileSize)

		if tileCount == 1 {
			name = "tundraHalfMid"
		} else if i == 0 {
			name = "tundraHalfLeft"
		} else if i == tileCount-1 {
			name = "tundraHalfRight"
		} else {
			name = "tundraHalfMid"
		}

		sprite = assets.Tiles[name]
		if sprite != nil {
			p.Tiles = append(p.Tiles, &Tile{X: tileX, Y: y, Name: name, Sprite: sprite})
		}
	}

	return p
}

func NewGroundPlatform(x, y float64, tileCount int, height int, assets *Assets, name string) *Platform {
	if height < 1 {
		height = 1
	}

	p := &Platform{
		X:      x,
		Y:      y,
		Width:  float64(tileCount * TileSize),
		Height: float64(height * TileSize),
		Tiles:  make([]*Tile, 0),
		Name:   name,
	}

	// Build tiles for each row (from top to bottom)
	for row := 0; row < height; row++ {
		tileY := y + float64(row*TileSize)

		for col := 0; col < tileCount; col++ {
			var sprite *ebiten.Image
			var name string
			tileX := x + float64(col*TileSize)

			if row == 0 {
				// Top row uses tundraLeft/Mid/Right
				if tileCount == 1 {
					name = "tundraMid"
				} else if col == 0 {
					name = "tundraLeft"
				} else if col == tileCount-1 {
					name = "tundraRight"
				} else {
					name = "tundraMid"
				}
			} else {
				// Lower rows use tundraCenter for fill
				name = "tundraCenter"
			}

			sprite = assets.Tiles[name]
			if sprite != nil {
				p.Tiles = append(p.Tiles, &Tile{X: tileX, Y: tileY, Name: name, Sprite: sprite})
			}
		}
	}

	return p
}

// CrackingIce is a platform that cracks and disappears when stood on
type CrackingIce struct {
	X, Y          float64
	Width, Height float64
	Name          string
	Frames        []*ebiten.Image
	CurrentFrame  int
	AnimTick      int
	IsCracking    bool
	IsDestroyed   bool
}

const CrackAnimSpeed = 8 // Ticks per frame

func NewCrackingIce(x, y float64, assets *Assets, name string) *CrackingIce {
	w, h := float64(TileSize), float64(TileSize)
	if len(assets.CrackedIceFrames) > 0 && assets.CrackedIceFrames[0] != nil {
		bounds := assets.CrackedIceFrames[0].Bounds()
		w, h = float64(bounds.Dx()), float64(bounds.Dy())
	}

	return &CrackingIce{
		X:            x,
		Y:            y,
		Width:        w,
		Height:       h,
		Name:         name,
		Frames:       assets.CrackedIceFrames,
		CurrentFrame: 0,
		IsCracking:   false,
		IsDestroyed:  false,
	}
}

func (c *CrackingIce) Update() {
	if c.IsDestroyed {
		return
	}

	if c.IsCracking {
		c.AnimTick++
		if c.AnimTick >= CrackAnimSpeed {
			c.AnimTick = 0
			c.CurrentFrame++
			if c.CurrentFrame >= len(c.Frames) {
				c.IsDestroyed = true
			}
		}
	}
}

func (c *CrackingIce) StartCracking() {
	if !c.IsCracking && !c.IsDestroyed {
		c.IsCracking = true
	}

}

func (c *CrackingIce) Draw(screen *ebiten.Image, cameraX float64, debugMode bool) {
	if c.IsDestroyed || len(c.Frames) == 0 {
		return
	}

	frame := c.CurrentFrame
	if frame >= len(c.Frames) {
		frame = len(c.Frames) - 1
	}

	sprite := c.Frames[frame]
	if sprite == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(c.X-cameraX, c.Y)
	screen.DrawImage(sprite, op)

	// Draw debug info
	if debugMode {
		ebitenutil.DebugPrintAt(screen, c.Name, int(c.X-cameraX), int(c.Y-12))

		x := float32(c.X - cameraX)
		y := float32(c.Y)
		w := float32(c.Width)
		h := float32(c.Height)

		// Draw cyan rectangle outline for cracking ice hitbox
		strokeWidth := float32(2)
		col := color.RGBA{0, 255, 255, 255}

		vector.FillRect(screen, x, y, w, strokeWidth, col, false)
		vector.FillRect(screen, x, y+h-strokeWidth, w, strokeWidth, col, false)
		vector.FillRect(screen, x, y, strokeWidth, h, col, false)
		vector.FillRect(screen, x+w-strokeWidth, y, strokeWidth, h, col, false)
	}
}

func (c *CrackingIce) GetBounds() (x, y, w, h float64) {
	return c.X, c.Y, c.Width, c.Height
}

func (p *Platform) Draw(screen *ebiten.Image, cameraX float64, debugMode bool) {
	for _, tile := range p.Tiles {
		if tile.Sprite == nil {
			continue
		}

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(tile.X-cameraX, tile.Y)
		screen.DrawImage(tile.Sprite, op)

		// Draw tile name above sprite in debug mode
		if debugMode && tile.Name != "" {
			labelX := int(tile.X - cameraX)
			labelY := int(tile.Y - 12)
			ebitenutil.DebugPrintAt(screen, tile.Name, labelX, labelY)
		}
	}

	// Label platforms in debug mode
	if debugMode {
		labelX := int(p.X - cameraX)
		labelY := int(p.Y)
		ebitenutil.DebugPrintAt(screen, p.Name, labelX, labelY)
	}

	// Draw platform collision box in debug mode
	if debugMode {
		x := float32(p.X - cameraX)
		y := float32(p.Y)
		w := float32(p.Width)
		h := float32(p.Height)

		// Draw red rectangle outline for platform hitbox
		strokeWidth := float32(2)
		col := color.RGBA{255, 0, 0, 255}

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

func (p *Platform) GetBounds() (x, y, w, h float64) {
	return p.X, p.Y, p.Width, p.Height
}
