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

const sampleRate = 44100

type Assets struct {
	Background *ebiten.Image
	Tiles      map[string]*ebiten.Image

	// Player animations
	PlayerIdle    *ebiten.Image
	PlayerWalking []*ebiten.Image
	PlayerRunning []*ebiten.Image
	PlayerJumping []*ebiten.Image
	PlayerDying   []*ebiten.Image

	// Audio
	AudioContext  *audio.Context
	FallOutSound  []byte
	SpikeHitSound []byte
	IceCrackSound []byte
	JumpSound     []byte
	WalkingSound  []byte

	// Background music
	MainTheme  []byte
	MainTheme2 []byte

	// Cracking ice animation
	CrackedIceFrames []*ebiten.Image

	// Enemy animations
	ElfRunningFrames []*ebiten.Image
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

	// Load elf enemy animation frames
	assets.ElfRunningFrames, err = loadAnimationFrames("assets/enemies/runningElf/running/Run", 15)
	if err != nil {
		return nil, fmt.Errorf("failed to load elf running animation: %w", err)
	}

	// Load player animations
	err = assets.loadPlayerAnimations()
	if err != nil {
		return nil, err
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

	a.PlayerIdle, err = loadImage("assets/player/player_idl.png")
	if err != nil {
		return fmt.Errorf("failed to load idle sprite: %w", err)
	}

	a.PlayerWalking, err = loadAnimationFrames("assets/player/walking/Walk", 13)
	if err != nil {
		return fmt.Errorf("failed to load walking animation: %w", err)
	}

	a.PlayerRunning, err = loadAnimationFrames("assets/player/running/Run", 11)
	if err != nil {
		return fmt.Errorf("failed to load running animation: %w", err)
	}

	a.PlayerJumping, err = loadAnimationFrames("assets/player/jumping/Jump", 12)
	if err != nil {
		return fmt.Errorf("failed to load jumping animation: %w", err)
	}

	a.PlayerDying, err = loadAnimationFrames("assets/player/dying/Dead", 15)
	if err != nil {
		return fmt.Errorf("failed to load dying animation: %w", err)
	}

	return nil
}

func loadAnimationFrames(basePath string, count int) ([]*ebiten.Image, error) {
	frames := make([]*ebiten.Image, count)
	for i := 1; i <= count; i++ {
		path := fmt.Sprintf("%s (%d).png", basePath, i)
		img, err := loadImage(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load frame %d: %w", i, err)
		}
		frames[i-1] = img
	}
	return frames, nil
}

func loadImage(path string) (*ebiten.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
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
	player.Play()
}

func (a *Assets) PlaySpikeHitSound() {
	if a.SpikeHitSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.SpikeHitSound)
	player.Play()
}

func (a *Assets) PlayIceCrackSound() {
	if a.IceCrackSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.IceCrackSound)
	player.Play()
}

func (a *Assets) PlayJumpSound() {
	if a.JumpSound == nil || a.AudioContext == nil {
		return
	}
	player := a.AudioContext.NewPlayerFromBytes(a.JumpSound)
	player.Play()
}
