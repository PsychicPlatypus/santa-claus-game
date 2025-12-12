package game

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 1440
	ScreenHeight = 720
)

type GameState int

const (
	StatePlaying GameState = iota
	StateLevelComplete
	StateGameOver
	StateVictory
)

type Game struct {
	Assets       *Assets
	Player       *Player
	CurrentLevel *Level
	LevelNum     int
	MaxLevels    int
	State        GameState
	CameraX      float64
	DebugMode    bool
	debugKeyHeld bool

	// Background music
	musicPlayer     *audio.Player
	currentMusicNum int

	// Walking sound
	walkingSoundPlayer *audio.Player
}

func NewGame() (*Game, error) {
	assets, err := LoadAssets()
	if err != nil {
		return nil, fmt.Errorf("failed to load assets: %w", err)
	}

	g := &Game{
		Assets:    assets,
		LevelNum:  1,
		MaxLevels: 3,
		State:     StatePlaying,
	}

	g.loadLevel(g.LevelNum)

	return g, nil
}

func (g *Game) loadLevel(levelNum int) {
	g.CurrentLevel = NewLevel(g.Assets, levelNum)
	g.Player = NewPlayer(
		g.CurrentLevel.PlayerStartX,
		g.CurrentLevel.PlayerStartY,
		g.Assets,
	)
	g.CameraX = 0
	g.State = StatePlaying

	// Play appropriate music for this level
	g.playMusicForLevel(levelNum)
}

func (g *Game) playMusicForLevel(levelNum int) {
	// Determine which music track to use
	musicNum := 1
	if levelNum >= 3 {
		musicNum = 2
	}

	// Don't restart if already playing the correct track
	if g.musicPlayer != nil && g.currentMusicNum == musicNum && g.musicPlayer.IsPlaying() {
		return
	}

	// Stop current music if playing
	if g.musicPlayer != nil {
		g.musicPlayer.Close()
		g.musicPlayer = nil
	}

	// Select the music data
	var musicData []byte
	if musicNum == 1 {
		musicData = g.Assets.MainTheme
	} else {
		musicData = g.Assets.MainTheme2
	}

	if musicData == nil {
		return
	}

	// Create an infinite loop for the music
	loop := audio.NewInfiniteLoop(bytes.NewReader(musicData), int64(len(musicData)))

	// Create and start the player
	player, err := g.Assets.AudioContext.NewPlayer(loop)
	if err != nil {
		return
	}

	player.Play()
	g.musicPlayer = player
	g.currentMusicNum = musicNum
}

func (g *Game) Update() error {
	// Toggle debug mode with '=' key
	if ebiten.IsKeyPressed(ebiten.KeyEqual) {
		if !g.debugKeyHeld {
			g.DebugMode = !g.DebugMode
			g.debugKeyHeld = true
		}
	} else {
		g.debugKeyHeld = false
	}

	switch g.State {
	case StatePlaying:
		g.updatePlaying()
	case StateLevelComplete:
		g.updateLevelComplete()
	case StateGameOver:
		g.updateGameOver()
	case StateVictory:
		g.updateVictory()
	}

	return nil
}

func (g *Game) updatePlaying() {
	// Get all collidable platforms (including non-destroyed cracking ice)
	allPlatforms := g.CurrentLevel.GetAllCollidablePlatforms()

	// Update player
	g.Player.Update(allPlatforms)

	// Update cracking ice (animation and check if player is standing on it)
	if g.CurrentLevel.UpdateCrackingIce(g.Player) {
		g.Assets.PlayIceCrackSound()
	}

	// Update enemies
	g.CurrentLevel.UpdateEnemies(allPlatforms, g.Player.X)

	// Update camera to follow player
	g.updateCamera()

	// Check if player reached flag
	if !g.Player.IsDead && g.CurrentLevel.CheckFlagCollision(g.Player) {
		if g.LevelNum >= g.MaxLevels {
			g.State = StateVictory
		} else {
			g.State = StateLevelComplete
		}
	}

	// Check if player hit a hazard - trigger death animation
	if !g.Player.IsDead && g.CurrentLevel.CheckHazardCollision(g.Player) {
		g.Player.Die()
		g.Assets.PlaySpikeHitSound()
	}

	// Check if player touched an enemy - trigger death animation
	if !g.Player.IsDead && g.CurrentLevel.CheckEnemyCollision(g.Player) {
		g.Player.Die()
	}

	// Check if player fell off level - trigger death animation
	if !g.Player.IsDead && g.CurrentLevel.CheckPlayerFell(g.Player) {
		g.Player.Die()
		g.Assets.PlayFallOutSound()
	}

	// Wait for death animation to finish before showing game over
	if g.Player.IsDeathAnimationFinished() {
		g.State = StateGameOver
	}
}

func (g *Game) updateCamera() {
	// Camera follows player with some smoothing
	targetX := g.Player.X - ScreenWidth/3

	// Clamp camera to level bounds
	if targetX < 0 {
		targetX = 0
	}
	maxCameraX := g.CurrentLevel.Width - ScreenWidth
	if targetX > maxCameraX {
		targetX = maxCameraX
	}

	// Smooth camera movement
	g.CameraX += (targetX - g.CameraX) * 0.1
}

func (g *Game) updateLevelComplete() {
	// Press Enter or Space to continue to next level
	if ebiten.IsKeyPressed(ebiten.KeyEnter) || ebiten.IsKeyPressed(ebiten.KeySpace) {
		g.LevelNum++
		g.loadLevel(g.LevelNum)
	}
}

func (g *Game) updateGameOver() {
	// Press R to restart current level
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		g.loadLevel(g.LevelNum)
	}
}

func (g *Game) updateVictory() {
	// Press R to restart from level 1
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		g.LevelNum = 1
		g.loadLevel(g.LevelNum)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw background
	g.drawBackground(screen)

	// Draw debug grid first (behind everything else)
	if g.DebugMode {
		g.drawDebugGrid(screen)
	}

	// Draw level (platforms and flag)
	g.CurrentLevel.Draw(screen, g.CameraX, g.DebugMode)

	// Draw player
	g.Player.Draw(screen, g.CameraX, g.DebugMode)

	// Draw UI
	g.drawUI(screen)
}

func (g *Game) drawDebugGrid(screen *ebiten.Image) {
	gridSize := 100 // Grid spacing in pixels
	labelInterval := 200 // Show labels every 200 pixels

	// Calculate visible range based on camera
	startX := int(g.CameraX) - (int(g.CameraX) % gridSize)
	endX := int(g.CameraX) + ScreenWidth + gridSize

	// Grid line color (semi-transparent white)
	gridColor := color.RGBA{255, 255, 255, 40}
	majorGridColor := color.RGBA{255, 255, 255, 80}

	// Draw vertical lines
	for x := startX; x <= endX; x += gridSize {
		screenX := float32(x) - float32(g.CameraX)
		col := gridColor
		if x%labelInterval == 0 {
			col = majorGridColor
		}
		vector.DrawFilledRect(screen, screenX, 0, 1, ScreenHeight, col, false)
	}

	// Draw horizontal lines
	for y := 0; y <= ScreenHeight; y += gridSize {
		col := gridColor
		if y%labelInterval == 0 {
			col = majorGridColor
		}
		vector.DrawFilledRect(screen, 0, float32(y), ScreenWidth, 1, col, false)
	}

	// Draw coordinate labels at major intersections
	for x := startX; x <= endX; x += labelInterval {
		screenX := int(float64(x) - g.CameraX)
		if screenX >= -50 && screenX <= ScreenWidth {
			for y := 0; y <= ScreenHeight; y += labelInterval {
				label := fmt.Sprintf("%d,%d", x, y)
				ebitenutil.DebugPrintAt(screen, label, screenX+2, y+2)
			}
		}
	}

	// Draw mouse/player position
	px, py := int(g.Player.X), int(g.Player.Y)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Player: %d, %d", px, py), 10, 60)
}

func (g *Game) drawBackground(screen *ebiten.Image) {
	if g.Assets.Background == nil {
		// Fallback: fill with sky blue
		screen.Fill(color.RGBA{135, 206, 235, 255})
		return
	}

	bounds := g.Assets.Background.Bounds()
	bgW := float64(bounds.Dx())
	bgH := float64(bounds.Dy())

	// Scale background to fit screen height
	scale := float64(ScreenHeight) / bgH

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)

	// Parallax scrolling - background moves slower than foreground
	parallaxX := -g.CameraX * 0.3
	op.GeoM.Translate(parallaxX, 0)

	screen.DrawImage(g.Assets.Background, op)

	// Draw second copy if needed for seamless scrolling
	scaledWidth := bgW * scale
	if parallaxX+scaledWidth < ScreenWidth {
		op2 := &ebiten.DrawImageOptions{}
		op2.GeoM.Scale(scale, scale)
		op2.GeoM.Translate(parallaxX+scaledWidth, 0)
		screen.DrawImage(g.Assets.Background, op2)
	}
}

func (g *Game) drawUI(screen *ebiten.Image) {
	switch g.State {
	case StatePlaying:
		debugStatus := ""
		if g.DebugMode {
			debugStatus = "  [DEBUG ON]"
		}
		ebitenutil.DebugPrint(screen, fmt.Sprintf("Level %d/%d%s\nArrows/WASD: Move  Space/Up/W: Jump  =: Toggle Debug", g.LevelNum, g.MaxLevels, debugStatus))
	case StateLevelComplete:
		ebitenutil.DebugPrintAt(screen, "LEVEL COMPLETE!", ScreenWidth/2-60, ScreenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, "Press ENTER or SPACE to continue", ScreenWidth/2-120, ScreenHeight/2+10)
	case StateGameOver:
		ebitenutil.DebugPrintAt(screen, "GAME OVER", ScreenWidth/2-40, ScreenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, "Press R to restart", ScreenWidth/2-70, ScreenHeight/2+10)
	case StateVictory:
		ebitenutil.DebugPrintAt(screen, "YOU WIN!", ScreenWidth/2-35, ScreenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, "Congratulations! Press R to play again", ScreenWidth/2-140, ScreenHeight/2+10)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
