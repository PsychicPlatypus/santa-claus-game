package game

import (
	"fmt"
	"image"
	_ "image/png"
	"io"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// Hitbox represents a bounding box relative to sprite origin
type Hitbox struct {
	OffsetX float64 // Offset from sprite left edge
	OffsetY float64 // Offset from sprite top edge
	Width   float64
	Height  float64
}

// CalculateHitboxFromImage analyzes an image and returns a hitbox
// that tightly bounds the visible (non-transparent) pixels
func CalculateHitboxFromImage(img image.Image, targetWidth, targetHeight float64) Hitbox {
	bounds := img.Bounds()
	imgW := bounds.Dx()
	imgH := bounds.Dy()

	// Find the bounding box of non-transparent pixels
	minX, minY := imgW, imgH
	maxX, maxY := 0, 0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			// Consider pixel visible if alpha > 50% (32767 is half of 65535)
			if a > 32767 {
				localX := x - bounds.Min.X
				localY := y - bounds.Min.Y
				if localX < minX {
					minX = localX
				}
				if localX > maxX {
					maxX = localX
				}
				if localY < minY {
					minY = localY
				}
				if localY > maxY {
					maxY = localY
				}
			}
		}
	}

	// If no visible pixels found, return full bounds
	if minX > maxX || minY > maxY {
		return Hitbox{0, 0, targetWidth, targetHeight}
	}

	// Calculate scale factors
	scaleX := targetWidth / float64(imgW)
	scaleY := targetHeight / float64(imgH)

	// Return hitbox scaled to target dimensions
	return Hitbox{
		OffsetX: float64(minX) * scaleX,
		OffsetY: float64(minY) * scaleY,
		Width:   float64(maxX-minX+1) * scaleX,
		Height:  float64(maxY-minY+1) * scaleY,
	}
}

// CalculateAverageHitbox calculates an average hitbox from multiple images
// Useful for animation frames where we want consistent collision
func CalculateAverageHitbox(images []image.Image, targetWidth, targetHeight float64) Hitbox {
	if len(images) == 0 {
		return Hitbox{0, 0, targetWidth, targetHeight}
	}

	var totalOffX, totalOffY, totalW, totalH float64
	for _, img := range images {
		hb := CalculateHitboxFromImage(img, targetWidth, targetHeight)
		totalOffX += hb.OffsetX
		totalOffY += hb.OffsetY
		totalW += hb.Width
		totalH += hb.Height
	}

	n := float64(len(images))
	return Hitbox{
		OffsetX: totalOffX / n,
		OffsetY: totalOffY / n,
		Width:   totalW / n,
		Height:  totalH / n,
	}
}

// CalculateUnionHitbox calculates a hitbox that encompasses all frames
// This ensures no frame's visible pixels extend outside the hitbox
func CalculateUnionHitbox(images []image.Image, targetWidth, targetHeight float64) Hitbox {
	if len(images) == 0 {
		return Hitbox{0, 0, targetWidth, targetHeight}
	}

	bounds := images[0].Bounds()
	imgW := bounds.Dx()
	imgH := bounds.Dy()

	// Find union of all visible pixels across all frames
	minX, minY := imgW, imgH
	maxX, maxY := 0, 0

	for _, img := range images {
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 32767 {
					localX := x - b.Min.X
					localY := y - b.Min.Y
					if localX < minX {
						minX = localX
					}
					if localX > maxX {
						maxX = localX
					}
					if localY < minY {
						minY = localY
					}
					if localY > maxY {
						maxY = localY
					}
				}
			}
		}
	}

	if minX > maxX || minY > maxY {
		return Hitbox{0, 0, targetWidth, targetHeight}
	}

	scaleX := targetWidth / float64(imgW)
	scaleY := targetHeight / float64(imgH)

	return Hitbox{
		OffsetX: float64(minX) * scaleX,
		OffsetY: float64(minY) * scaleY,
		Width:   float64(maxX-minX+1) * scaleX,
		Height:  float64(maxY-minY+1) * scaleY,
	}
}

const sampleRate = 44100

// Volume levels (1.0 = default, 0.5 = half, 2.0 = double)
const (
	MusicVolume      = 0.3 // Background music volume
	SFXVolume        = 0.8 // General sound effects volume
	WalkingVolume    = 1.5 // Walking sound (needs to be louder)
	JumpVolume       = 1.2 // Jump sound (needs to be louder)
)

type Assets struct {
	Background *ebiten.Image
	Tiles      map[string]*ebiten.Image

	// Player animations
	PlayerIdle    *ebiten.Image
	PlayerWalking []*ebiten.Image
	PlayerRunning []*ebiten.Image
	PlayerJumping []*ebiten.Image
	PlayerDying   []*ebiten.Image

	// Weapons
	BottleSprite *ebiten.Image

	// Audio
	AudioContext  *audio.Context
	FallOutSound  []byte
	SpikeHitSound []byte
	IceCrackSound []byte
	JumpSound     []byte
	WalkingSound  []byte
	ThrowSound    []byte
	ElfDeathSound []byte

	// Background music
	MainTheme  []byte
	MainTheme2 []byte

	// Cracking ice animation
	CrackedIceFrames []*ebiten.Image

	// Enemy animations
	ElfRunningFrames []*ebiten.Image

	// Calculated hitboxes based on visible pixels
	PlayerHitbox Hitbox
	EnemyHitbox  Hitbox
}

func LoadAssets() (*Assets, error) {
	assets := &Assets{
		Tiles:        make(map[string]*ebiten.Image),
		AudioContext: audio.NewContext(sampleRate),
	}

	var err error

	// Load background
	assets.Background, err = loadImage("assets/background/mount_elbrus.png")
	if err != nil {
		return nil, err
	}

	// Load sound effects
	assets.FallOutSound, err = loadWavSound("assets/sounds/fall_out.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load fall_out sound: %w", err)
	}

	assets.SpikeHitSound, err = loadWavSound("assets/sounds/ice_stab.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load ice_stab sound: %w", err)
	}

	assets.IceCrackSound, err = loadWavSound("assets/sounds/ice_crack.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load ice_crack sound: %w", err)
	}

	assets.JumpSound, err = loadWavSound("assets/sounds/jump.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load jump sound: %w", err)
	}

	assets.WalkingSound, err = loadWavSound("assets/sounds/walking.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load walking sound: %w", err)
	}

	assets.ThrowSound, err = loadWavSound("assets/sounds/throw.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load throw sound: %w", err)
	}

	assets.ElfDeathSound, err = loadWavSound("assets/sounds/elf_death.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load elf death sound: %w", err)
	}

	// Load background music
	assets.MainTheme, err = loadWavSound("assets/sounds/main_theme.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load main_theme: %w", err)
	}

	assets.MainTheme2, err = loadWavSound("assets/sounds/main_theme_2.wav", assets.AudioContext)
	if err != nil {
		return nil, fmt.Errorf("failed to load main_theme_2: %w", err)
	}

	// Load cracked ice animation frames
	assets.CrackedIceFrames = make([]*ebiten.Image, 5)
	for i := 1; i <= 5; i++ {
		path := fmt.Sprintf("assets/terrain/crackedIce/iceBlock%d.png", i)
		img, err := loadImage(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load cracked ice frame %d: %w", i, err)
		}
		assets.CrackedIceFrames[i-1] = img
	}

	// Load elf enemy animation frames and calculate hitbox
	var rawElfFrames []image.Image
	assets.ElfRunningFrames, rawElfFrames, err = loadAnimationFramesWithRaw("assets/enemies/runningElf/running/Run", 15)
	if err != nil {
		return nil, fmt.Errorf("failed to load elf running animation: %w", err)
	}
	// Enemy render dimensions (from enemy.go constants)
	const enemyWidth = 80.0
	const enemyHeight = 80.0
	assets.EnemyHitbox = CalculateUnionHitbox(rawElfFrames, enemyWidth, enemyHeight)

	// Load player animations
	err = assets.loadPlayerAnimations()
	if err != nil {
		return nil, err
	}

	// Load bottle sprite
	assets.BottleSprite, err = loadImage("assets/player/weapon/bottle.png")
	if err != nil {
		return nil, fmt.Errorf("failed to load bottle sprite: %w", err)
	}

	// Load individual terrain tiles (Kenney assets)
	tileNames := []string{
		// Snow platform tiles
		"tundraHalfLeft", "tundraHalfMid", "tundraHalfRight",
		// Tundra/ground tiles
		"tundraLeft", "tundraMid", "tundraRight",
		"tundraCenter", "tundraCenter_rounded",
		"tundraHillLeft", "tundraHillRight",
		"tundraHillLeft2", "tundraHillRight2",
		"tundraCliffLeft", "tundraCliffRight",
		"tundraHalfLeft", "tundraHalfMid", "tundraHalfRight",
		// Ice blocks
		"iceBlock", "iceBlockAlt",
		"iceBlockHalf", "iceBlockHalfAlt",
		// Decorations
		"snowHill", "snowHillLow",
		"snowBall", "snowBallBig",
		"rock", "rockAlt",
		"pineSapling", "pineSaplingAlt",
		"tree", "treeTop", "treeTrunk",
		"caneRed", "caneRedTop",
		"caneGreen", "caneGreenTop",
		// Spikes (hazards)
		"spikesTop", "spikesBottom",
	}

	for _, name := range tileNames {
		img, err := loadImage("assets/terrain/" + name + ".png")
		if err != nil {
			// Skip missing tiles, don't fail
			continue
		}
		assets.Tiles[name] = img
	}

	return assets, nil
}

func (a *Assets) loadPlayerAnimations() error {
	var err error
	var rawIdle image.Image
	var rawWalking, rawRunning, rawJumping []image.Image

	// Player render dimensions (from player.go constants)
	const playerWidth = 100.0
	const playerHeight = 90.0

	a.PlayerIdle, rawIdle, err = loadImageWithRaw("assets/player/player_idl.png")
	if err != nil {
		return fmt.Errorf("failed to load idle sprite: %w", err)
	}

	a.PlayerWalking, rawWalking, err = loadAnimationFramesWithRaw("assets/player/walking/Walk", 13)
	if err != nil {
		return fmt.Errorf("failed to load walking animation: %w", err)
	}

	a.PlayerRunning, rawRunning, err = loadAnimationFramesWithRaw("assets/player/running/Run", 11)
	if err != nil {
		return fmt.Errorf("failed to load running animation: %w", err)
	}

	a.PlayerJumping, rawJumping, err = loadAnimationFramesWithRaw("assets/player/jumping/Jump", 12)
	if err != nil {
		return fmt.Errorf("failed to load jumping animation: %w", err)
	}

	a.PlayerDying, err = loadAnimationFrames("assets/player/dying/Dead", 15)
	if err != nil {
		return fmt.Errorf("failed to load dying animation: %w", err)
	}

	// Collect all gameplay-relevant frames for hitbox calculation
	// (exclude dying animation as it's not used for collision)
	allRawImages := []image.Image{rawIdle}
	allRawImages = append(allRawImages, rawWalking...)
	allRawImages = append(allRawImages, rawRunning...)
	allRawImages = append(allRawImages, rawJumping...)

	// Calculate union hitbox that encompasses all animation frames
	a.PlayerHitbox = CalculateUnionHitbox(allRawImages, playerWidth, playerHeight)

	return nil
}

func loadAnimationFrames(basePath string, count int) ([]*ebiten.Image, error) {
	frames, _, err := loadAnimationFramesWithRaw(basePath, count)
	return frames, err
}

func loadAnimationFramesWithRaw(basePath string, count int) ([]*ebiten.Image, []image.Image, error) {
	frames := make([]*ebiten.Image, count)
	rawImages := make([]image.Image, count)
	for i := 1; i <= count; i++ {
		path := fmt.Sprintf("%s (%d).png", basePath, i)
		ebitenImg, rawImg, err := loadImageWithRaw(path)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to load frame %d: %w", i, err)
		}
		frames[i-1] = ebitenImg
		rawImages[i-1] = rawImg
	}
	return frames, rawImages, nil
}

func loadImage(path string) (*ebiten.Image, error) {
	ebitenImg, _, err := loadImageWithRaw(path)
	return ebitenImg, err
}

func loadImageWithRaw(path string) (*ebiten.Image, image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, nil, err
	}

	return ebiten.NewImageFromImage(img), img, nil
}

// GetTileSize returns the standard tile size for Kenney assets (70x70)
func GetTileSize() int {
	return 70
}

func loadWavSound(path string, context *audio.Context) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	stream, err := wav.DecodeWithSampleRate(sampleRate, file)
	if err != nil {
		return nil, err
	}

	// Read all bytes from the decoded stream
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (a *Assets) PlayFallOutSound() {
	if a.FallOutSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.FallOutSound)
	player.SetVolume(SFXVolume)
	player.Play()
}

func (a *Assets) PlaySpikeHitSound() {
	if a.SpikeHitSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.SpikeHitSound)
	player.SetVolume(SFXVolume)
	player.Play()
}

func (a *Assets) PlayIceCrackSound() {
	if a.IceCrackSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.IceCrackSound)
	player.SetVolume(SFXVolume)
	player.Play()
}

func (a *Assets) PlayJumpSound() {
	if a.JumpSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.JumpSound)
	player.SetVolume(JumpVolume)
	player.Play()
}

func (a *Assets) PlayThrowSound() {
	if a.ThrowSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.ThrowSound)
	player.SetVolume(SFXVolume)
	player.Play()
}

func (a *Assets) PlayElfDeathSound() {
	if a.ElfDeathSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.ElfDeathSound)
	player.SetVolume(SFXVolume)
	player.Play()
}
