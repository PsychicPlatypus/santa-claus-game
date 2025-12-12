package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Flag struct {
	X, Y          float64
	Width, Height float64
}

type Decoration struct {
	X, Y   float64
	Sprite *ebiten.Image
}

type Hazard struct {
	X, Y          float64
	Width, Height float64
	Sprite        *ebiten.Image
}

type Level struct {
	Platforms    []*Platform
	CrackingIce  []*CrackingIce
	Decorations  []*Decoration
	Hazards      []*Hazard
	Enemies      []*Enemy
	Flag         *Flag
	PlayerStartX float64
	PlayerStartY float64
	Width        float64
	Height       float64
}

func NewLevel(assets *Assets, levelNum int) *Level {
	switch levelNum {
	case 1:
		return createLevel1(assets)
	case 2:
		return createLevel2(assets)
	case 3:
		return createLevel3(assets)
	default:
		return createLevel1(assets)
	}
}

func (l *Level) addDecoration(x, y float64, sprite *ebiten.Image) {
	if sprite != nil {
		l.Decorations = append(l.Decorations, &Decoration{X: x, Y: y, Sprite: sprite})
	}
}

func (l *Level) addHazard(x, y float64, sprite *ebiten.Image) {
	if sprite != nil {
		bounds := sprite.Bounds()
		l.Hazards = append(l.Hazards, &Hazard{
			X:      x,
			Y:      y,
			Width:  float64(bounds.Dx()),
			Height: (float64(bounds.Dy())),
			Sprite: sprite,
		})
	}
}

func createLevel1(assets *Assets) *Level {
	level := &Level{
		PlayerStartX: 100,
		PlayerStartY: 500,
		Width:        2880,
		Height:       720,
	}

	// Ground sections (using tundra tiles)
	level.Platforms = append(level.Platforms, NewGroundPlatform(0, 550, 4, 1, assets, "ground 1"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(630, 650, 5, 1, assets, "ground 2"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(1190, 650, 6, 1, assets, "ground 3"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(1800, 650, 6, 1, assets, "ground 4"))

	// Floating snow platforms - tier 1 (lower)
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(300, 550, 2, assets, "platform 1 1"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(550, 480, 3, assets, "platform 1 2"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(900, 520, 2, assets, "platform 1 3"))

	// Floating platforms - tier 2 (middle)
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1200, 360, 5, assets, "platform 2 1"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1650, 430, 2, assets, "platform 2 2"))

	// Cracking ice obstacles
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1500, 580, assets, "crackIce 1"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1500, 510, assets, "crackIce 2"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1850, 330, assets, "crackIce 3"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(2100, 280, assets, "crackIce 4"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(2400, 350, assets, "crackIce 5"))

	// Final platform with flag
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2650, 250, 3, assets, "goal"))

	// Flag at the end
	level.Flag = &Flag{
		X:      2720,
		Y:      170,
		Width:  40,
		Height: 80,
	}

	// === DECORATIONS ===
	// Pine trees on ground platforms
	level.addDecoration(50, 550-70, assets.Tiles["pineSapling"])
	level.addDecoration(180, 550-70, assets.Tiles["pineSaplingAlt"])

	level.addDecoration(700, 650-70, assets.Tiles["pineSaplingAlt"])
	level.addDecoration(850, 650-70, assets.Tiles["rock"])

	// Snow hills scattered around
	level.addDecoration(1250, 650-35, assets.Tiles["snowHillLow"])
	level.addDecoration(1400, 650-35, assets.Tiles["snowHill"])
	level.addDecoration(1900, 650-35, assets.Tiles["snowHillLow"])

	// Rocks
	level.addDecoration(2000, 650-40, assets.Tiles["rock"])

	// Snowballs
	level.addDecoration(750, 650-30, assets.Tiles["snowBall"])
	level.addDecoration(2100, 650-30, assets.Tiles["snowBallBig"])

	// Candy canes on platforms
	level.addDecoration(2700, 250-70, assets.Tiles["rockAlt"])

	// === HAZARDS ===
	// Spikes at the end of platform 1 2 (550, 480, width 210)

	level.addHazard(690, 480-70, assets.Tiles["spikesBottom"])
	level.addHazard(1200, 360-70, assets.Tiles["spikesBottom"])
	level.addHazard(1300, 360-70, assets.Tiles["spikesBottom"])
	level.addHazard(1400, 360-70, assets.Tiles["spikesBottom"])
	level.addHazard(1800, 650-70, assets.Tiles["spikesBottom"])
	level.addHazard(1900, 650-70, assets.Tiles["spikesBottom"])
	level.addHazard(2000, 650-70, assets.Tiles["spikesBottom"])
	level.addHazard(2100, 650-70, assets.Tiles["spikesBottom"])

	// === ENEMIES ===
	level.Enemies = append(level.Enemies, NewEnemy(800, 200, assets))
	level.Enemies = append(level.Enemies, NewEnemy(1800, 580, assets))

	return level
}

func createLevel2(assets *Assets) *Level {
	level := &Level{
		PlayerStartX: 100,
		PlayerStartY: 500,
		Width:        3200,
		Height:       720,
	}

	// Sparse ground - more gaps
	level.Platforms = append(level.Platforms, NewGroundPlatform(0, 650, 4, 1, assets, "ground 1"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(490, 650, 3, 1, assets, "ground 2"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(900, 650, 2, 1, assets, "ground 3"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(800, 300, 1, 10, assets, "ground 4"))

	level.Platforms = append(level.Platforms, NewGroundPlatform(1500, 200, 1, 10, assets, "ground 4"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(1900, 200, 1, 10, assets, "ground 4"))

	level.Platforms = append(level.Platforms, NewGroundPlatform(2940, 650, 4, 1, assets, "ground 5"))

	// Challenging platform layout - ascending path
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(200, 520, 2, assets, "plat 1"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(420, 450, 2, assets, "plat 2"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1180, 370, 2, assets, "plat 5"))

	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1600, 400, 4, assets, "plat 7"))

	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2180, 280, 2, assets, "plat 9"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2420, 220, 3, assets, "plat 10"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2680, 300, 2, assets, "plat 11"))

	// Cracking ice stepping stones
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(700, 300, assets, "crackIce 1"))

	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1050, 650, assets, "crackIce 3"))

	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1150, 650, assets, "crackIce 5"))

	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1250, 650, assets, "crackIce 7"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1120, 510, assets, "crackIce 8"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1400, 500, assets, "crackIce 9"))

	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1650, 200, assets, "crackIce 10"))

	// Flag
	level.Flag = &Flag{
		X:      3050,
		Y:      570,
		Width:  40,
		Height: 80,
	}

	// === Hazards ===
	level.addHazard(800, 300-70, assets.Tiles["spikesBottom"])
	level.addHazard(2500, 220-70, assets.Tiles["spikesBottom"])

	// === DECORATIONS ===
	// Trees at start
	level.addDecoration(30, 650-70, assets.Tiles["pineSapling"])
	level.addDecoration(150, 650-70, assets.Tiles["pineSaplingAlt"])

	level.addDecoration(950, 650-70, assets.Tiles["rockAlt"])

	// Snow decorations
	level.addDecoration(100, 650-35, assets.Tiles["snowHillLow"])
	level.addDecoration(600, 650-30, assets.Tiles["snowBall"])

	// Decorations near goal
	level.addDecoration(3000, 650-70, assets.Tiles["pineSapling"])
	level.addDecoration(3100, 650-35, assets.Tiles["snowHill"])
	level.addDecoration(3150, 650-70, assets.Tiles["rockAlt"])

	// === ENEMIES ===
	level.Enemies = append(level.Enemies, NewEnemy(600, 200, assets))
	level.Enemies = append(level.Enemies, NewEnemy(1800, 200, assets))
	level.Enemies = append(level.Enemies, NewEnemy(2000, 200, assets))

	return level
}

func createLevel3(assets *Assets) *Level {
	level := &Level{
		PlayerStartX: 100,
		PlayerStartY: 400,
		Width:        3600,
		Height:       720,
	}

	// Minimal ground - vertical challenge
	level.Platforms = append(level.Platforms, NewGroundPlatform(0, 500, 3, 1, assets, "ground 1"))
	level.Platforms = append(level.Platforms, NewGroundPlatform(3360, 300, 4, 1, assets, "ground 2"))

	// Vertical climbing section
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(100, 400, 2, assets, "climb 1"))

	level.Platforms = append(level.Platforms, NewPlatformFromTiles(460, 250, 2, assets, "climb 3"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(680, 180, 3, assets, "climb 4"))

	// High winding path
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(940, 150, 2, assets, "high 1"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1160, 120, 2, assets, "high 2"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1380, 160, 2, assets, "high 3"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1600, 200, 2, assets, "high 4"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(1820, 150, 2, assets, "high 5"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2040, 100, 3, assets, "high 6"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2320, 150, 2, assets, "high 7"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2540, 200, 2, assets, "high 8"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(2760, 150, 3, assets, "high 9"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(3040, 200, 2, assets, "high 10"))
	level.Platforms = append(level.Platforms, NewPlatformFromTiles(3220, 250, 2, assets, "high 11"))

	// Cracking ice obstacles on the high path
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(280, 320, assets, "crackIce 1"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(320, 320, assets, "crackIce 1"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(1530, 90, assets, "crackIce 1"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(2250, 80, assets, "crackIce 2"))
	level.CrackingIce = append(level.CrackingIce, NewCrackingIce(2970, 130, assets, "crackIce 3"))

	// Flag at the end
	level.Flag = &Flag{
		X:      3500,
		Y:      220,
		Width:  40,
		Height: 80,
	}

	// === DECORATIONS ===
	// Small decorations at start
	level.addDecoration(30, 500-70, assets.Tiles["pineSapling"])
	level.addDecoration(130, 500-35, assets.Tiles["snowHillLow"])

	// Snowballs on platforms
	level.addDecoration(960, 150-30, assets.Tiles["snowBall"])
	level.addDecoration(1400, 160-30, assets.Tiles["snowBall"])
	level.addDecoration(2080, 100-30, assets.Tiles["snowBallBig"])
	level.addDecoration(2580, 200-30, assets.Tiles["snowBall"])

	// Candy canes along the high path
	level.addDecoration(1200, 120-70, assets.Tiles["rock"])
	level.addDecoration(1860, 150-70, assets.Tiles["rockAlt"])
	level.addDecoration(2360, 150-70, assets.Tiles["rock"])
	level.addDecoration(2800, 150-70, assets.Tiles["rockAlt"])

	// Decorations near goal
	level.addDecoration(3400, 300-70, assets.Tiles["pineSaplingAlt"])
	level.addDecoration(3500, 300-35, assets.Tiles["snowHill"])
	level.addDecoration(3550, 300-70, assets.Tiles["rockAlt"])

	// === ENEMIES ===
	level.Enemies = append(level.Enemies, NewEnemy(500, 80, assets))
	level.Enemies = append(level.Enemies, NewEnemy(1200, 0, assets))
	level.Enemies = append(level.Enemies, NewEnemy(2000, 80, assets))
	level.Enemies = append(level.Enemies, NewEnemy(2800, 80, assets))

	return level
}

func (l *Level) Draw(screen *ebiten.Image, cameraX float64, debugMode bool) {
	// Draw decorations first (behind platforms)
	for _, d := range l.Decorations {
		if d.Sprite != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(d.X-cameraX, d.Y)
			screen.DrawImage(d.Sprite, op)
		}
	}

	// Draw all platforms
	for _, p := range l.Platforms {
		p.Draw(screen, cameraX, debugMode)
	}

	// Draw cracking ice
	for _, ice := range l.CrackingIce {
		ice.Draw(screen, cameraX, debugMode)
	}

	// Draw hazards
	for _, h := range l.Hazards {
		if h.Sprite != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(h.X-cameraX, h.Y)
			screen.DrawImage(h.Sprite, op)
		}

		// Draw hazard collision box in debug mode
		if debugMode {
			x := float32(h.X - cameraX)
			y := float32(h.Y)
			w := float32(h.Width)
			hh := float32(h.Height)

			// Draw orange rectangle outline for hazard hitbox
			strokeWidth := float32(2)
			col := color.RGBA{255, 165, 0, 255}

			// Top
			vector.DrawFilledRect(screen, x, y, w, strokeWidth, col, false)
			// Bottom
			vector.DrawFilledRect(screen, x, y+hh-strokeWidth, w, strokeWidth, col, false)
			// Left
			vector.DrawFilledRect(screen, x, y, strokeWidth, hh, col, false)
			// Right
			vector.DrawFilledRect(screen, x+w-strokeWidth, y, strokeWidth, hh, col, false)
		}
	}

	// Draw enemies
	for _, enemy := range l.Enemies {
		enemy.Draw(screen, cameraX, debugMode)
	}

	// Draw flag
	if l.Flag != nil {
		l.drawFlag(screen, cameraX)
	}
}

func (l *Level) drawFlag(screen *ebiten.Image, cameraX float64) {
	flagX := float32(l.Flag.X - cameraX)
	flagY := float32(l.Flag.Y)

	// Flag pole
	vector.DrawFilledRect(screen, flagX, flagY, 6, float32(l.Flag.Height), color.RGBA{139, 90, 43, 255}, false)

	// Flag cloth (red rectangle as flag)
	vector.DrawFilledRect(screen, flagX+6, flagY, 35, 30, color.RGBA{220, 20, 20, 255}, false)
}

func (l *Level) CheckFlagCollision(player *Player) bool {
	if l.Flag == nil {
		return false
	}

	return player.X < l.Flag.X+l.Flag.Width &&
		player.X+player.Width > l.Flag.X &&
		player.Y < l.Flag.Y+l.Flag.Height &&
		player.Y+player.Height > l.Flag.Y
}

func (l *Level) CheckHazardCollision(player *Player) bool {
	// Use player's hitbox for collision detection
	hx, hy, hw, hh := player.GetHitbox()

	for _, hazard := range l.Hazards {
		if hx < hazard.X+hazard.Width &&
			hx+hw > hazard.X &&
			hy < hazard.Y+hazard.Height &&
			hy+hh > hazard.Y {
			return true
		}
	}
	return false
}

func (l *Level) CheckPlayerFell(player *Player) bool {
	return player.Y > l.Height+100
}

// GetAllCollidablePlatforms returns all platforms including non-destroyed cracking ice
func (l *Level) GetAllCollidablePlatforms() []*Platform {
	platforms := make([]*Platform, 0, len(l.Platforms)+len(l.CrackingIce))
	platforms = append(platforms, l.Platforms...)

	// Add non-destroyed cracking ice as platforms
	for _, ice := range l.CrackingIce {
		if !ice.IsDestroyed {
			platforms = append(platforms, &Platform{
				X:      ice.X,
				Y:      ice.Y,
				Width:  ice.Width,
				Height: ice.Height,
				Name:   ice.Name,
			})
		}
	}

	return platforms
}

// UpdateCrackingIce updates all cracking ice and checks if player is standing on any
// Returns true if any ice just started cracking (for sound effect)
func (l *Level) UpdateCrackingIce(player *Player) bool {
	hx, hy, hw, hh := player.GetHitbox()
	playerBottom := hy + hh
	startedCracking := false

	for _, ice := range l.CrackingIce {
		if ice.IsDestroyed {
			continue
		}

		// Update animation
		ice.Update()

		// Check if player is standing ON this ice (feet touching top)
		// Player must be within horizontal bounds and feet at ice top
		if hx+hw > ice.X && hx < ice.X+ice.Width {
			// Check if player's feet are at the ice top (with small tolerance)
			if playerBottom >= ice.Y && playerBottom <= ice.Y+5 && player.OnGround {
				if !ice.IsCracking {
					startedCracking = true
				}
				ice.StartCracking()
			}
		}
	}

	return startedCracking
}

// UpdateEnemies updates all enemies with the given platforms and player position
func (l *Level) UpdateEnemies(platforms []*Platform, playerX float64) {
	for _, enemy := range l.Enemies {
		enemy.Update(platforms, playerX)
	}
}

// CheckEnemyCollision checks if any enemy is touching the player
func (l *Level) CheckEnemyCollision(player *Player) bool {
	for _, enemy := range l.Enemies {
		if enemy.CollidesWithPlayer(player) {
			return true
		}
	}
	return false
}
