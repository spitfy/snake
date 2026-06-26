package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 480
	gridSize     = 40
	gridWidth    = screenWidth / gridSize
	gridHeight   = screenHeight / gridSize

	initialSpeed = 160
	maxSpeed     = 60
	speedStep    = 10
)

//go:embed assets/background.png
var bgBytes []byte

//go:embed assets/snake_head.png
var headBytes []byte

//go:embed assets/snake_body.png
var bodyBytes []byte

//go:embed assets/food.png
var appleBytes []byte

type Point struct {
	X, Y int
}

type Direction Point

var (
	DirUp    = Direction{0, -1}
	DirDown  = Direction{0, 1}
	DirLeft  = Direction{-1, 0}
	DirRight = Direction{1, 0}
)

type Snake struct {
	body []Point
	dir  Direction
}

type Game struct {
	mu       sync.Mutex
	snake    Snake
	food     Point
	gameOver bool
	isPaused bool
	pKeyTime time.Time
	score    int
	tickChan chan struct{}
	nextDir  Direction
	fontFace *text.GoTextFaceSource

	bgImg    *ebiten.Image
	headImg  *ebiten.Image
	bodyImg  *ebiten.Image
	appleImg *ebiten.Image
}

func loadImg(imgBytes []byte) *ebiten.Image {
	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		log.Fatal("Ошибка декодирования изображения: ", err)
	}
	return ebiten.NewImageFromImage(img)
}

func NewGame() *Game {
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal("Не удалось загрузить шрифт:", err)
	}

	g := &Game{
		tickChan: make(chan struct{}, 1),
		fontFace: fontSource,

		bgImg:    loadImg(bgBytes),
		headImg:  loadImg(headBytes),
		bodyImg:  loadImg(bodyBytes),
		appleImg: loadImg(appleBytes),
	}
	g.reset()

	go func() {
		for {
			g.mu.Lock()
			currentDelay := initialSpeed - (g.score * speedStep)
			if currentDelay < maxSpeed {
				currentDelay = maxSpeed
			}
			g.mu.Unlock()

			timer := time.NewTimer(time.Duration(currentDelay) * time.Millisecond)
			<-timer.C
			g.tickChan <- struct{}{}
		}
	}()

	return g
}

func (g *Game) reset() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.snake = Snake{
		body: []Point{{X: 5, Y: 10}, {X: 4, Y: 10}, {X: 3, Y: 10}},
		dir:  DirRight,
	}
	g.nextDir = DirRight
	g.gameOver = false
	g.isPaused = false
	g.score = 0
	g.spawnFood()
}

func (g *Game) spawnFood() {
	for {
		g.food = Point{
			X: rand.Intn(gridWidth),
			Y: rand.Intn(gridHeight),
		}
		occupied := false
		for _, segment := range g.snake.body {
			if segment == g.food {
				occupied = true
				break
			}
		}
		if !occupied {
			break
		}
	}
}

func (g *Game) Update() error {
	if g.gameOver {
		if ebiten.IsKeyPressed(ebiten.KeySpace) {
			g.reset()
		}
		return nil
	}

	if ebiten.IsKeyPressed(ebiten.KeyP) || ebiten.IsKeyPressed(ebiten.KeyEscape) {
		if time.Since(g.pKeyTime) > 300*time.Millisecond {
			g.isPaused = !g.isPaused
			g.pKeyTime = time.Now()
		}
	}

	if g.isPaused {
		return nil
	}

	if (ebiten.IsKeyPressed(ebiten.KeyUp) || ebiten.IsKeyPressed(ebiten.KeyW)) && g.snake.dir != DirDown {
		g.nextDir = DirUp
	}
	if (ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS)) && g.snake.dir != DirUp {
		g.nextDir = DirDown
	}
	if (ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA)) && g.snake.dir != DirRight {
		g.nextDir = DirLeft
	}
	if (ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD)) && g.snake.dir != DirLeft {
		g.nextDir = DirRight
	}

	select {
	case <-g.tickChan:
		g.snake.dir = g.nextDir
		g.moveSnake()
	default:
	}

	return nil
}

func (g *Game) moveSnake() {
	g.mu.Lock()
	defer g.mu.Unlock()

	head := g.snake.body
	// ИСПРАВЛЕНО: берем координаты нулевого (первого) элемента слайса — текущей головы змейки
	newHead := Point{
		X: head[0].X + g.snake.dir.X,
		Y: head[0].Y + g.snake.dir.Y,
	}

	// Столкновение со стенами
	if newHead.X < 0 || newHead.X >= gridWidth || newHead.Y < 0 || newHead.Y >= gridHeight {
		g.gameOver = true
		return
	}

	// Столкновение с хвостом
	for _, segment := range g.snake.body {
		if newHead == segment {
			g.gameOver = true
			return
		}
	}

	g.snake.body = append([]Point{newHead}, g.snake.body...)

	if newHead == g.food {
		g.score++
		g.spawnFood()
	} else {
		g.snake.body = g.snake.body[:len(g.snake.body)-1]
	}
}
func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Отрисовка фона
	bgOp := &ebiten.DrawImageOptions{}
	// Если фон не равен 640x480, принудительно скейлим его под экран
	bgW, bgH := g.bgImg.Bounds().Dx(), g.bgImg.Bounds().Dy()
	bgOp.GeoM.Scale(float64(screenWidth)/float64(bgW), float64(screenHeight)/float64(bgH))
	screen.DrawImage(g.bgImg, bgOp)

	// 2. Отрисовка еды с динамическим скейлингом
	foodOp := &ebiten.DrawImageOptions{}
	fW, fH := g.appleImg.Bounds().Dx(), g.appleImg.Bounds().Dy()
	// Скейлим картинку фрукта из её исходного разрешения в целевой размер gridSize (20)
	foodOp.GeoM.Scale(float64(gridSize)/float64(fW), float64(gridSize)/float64(fH))
	foodOp.GeoM.Translate(float64(g.food.X*gridSize), float64(g.food.Y*gridSize))
	screen.DrawImage(g.appleImg, foodOp)

	// 3. Отрисовка змейки
	g.mu.Lock()
	for i, segment := range g.snake.body {
		op := &ebiten.DrawImageOptions{}

		if i == 0 {
			// --- РАБОТА С ГОЛОВОЙ (Скейлинг + Вращение) ---
			hW, hH := g.headImg.Bounds().Dx(), g.headImg.Bounds().Dy()

			// 1. Сдвигаем центр картинки в точку (0,0)
			op.GeoM.Translate(-float64(hW)/2, -float64(hH)/2)

			// 2. Вычисляем угол поворота на основе текущего направления движения
			var angle float64
			switch g.snake.dir {
			case DirRight:
				angle = 0
			case DirDown:
				angle = math.Pi / 2 // 90 градусов
			case DirLeft:
				angle = math.Pi // 180 градусов
			case DirUp:
				angle = -math.Pi / 2 // -90 градусов
			}

			// Наша базовая текстура головы по умолчанию должна смотреть НАПРАВО (0 градусов)
			op.GeoM.Rotate(angle)

			// 3. Масштабируем (скейлим) картинку головы под gridSize (20 пикселей)
			op.GeoM.Scale(float64(gridSize)/float64(hW), float64(gridSize)/float64(hH))

			// 4. Перемещаем повернутую и отскейленную голову на нужную ячейку поля
			// Смещаем на +gridSize/2, чтобы компенсировать центрирование в шаге 1
			op.GeoM.Translate(float64(segment.X*gridSize)+gridSize/2, float64(segment.Y*gridSize)+gridSize/2)

			screen.DrawImage(g.headImg, op)
		} else {
			// --- РАБОТА С ТЕЛОМ (Только скейлинг) ---
			bW, bH := g.bodyImg.Bounds().Dx(), g.bodyImg.Bounds().Dy()
			op.GeoM.Scale(float64(gridSize)/float64(bW), float64(gridSize)/float64(bH))
			op.GeoM.Translate(float64(segment.X*gridSize), float64(segment.Y*gridSize))

			screen.DrawImage(g.bodyImg, op)
		}
	}
	currentScore := g.score
	g.mu.Unlock()

	// --- ИНТЕРФЕЙС (UI) ---
	uiFace := &text.GoTextFace{Source: g.fontFace, Size: 16}
	opScore := &text.DrawOptions{}
	opScore.GeoM.Translate(10, 10)
	opScore.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, fmt.Sprintf("SCORE: %d", currentScore), uiFace, opScore)

	currentSPD := initialSpeed - (currentScore * speedStep)
	if currentSPD < maxSpeed {
		currentSPD = maxSpeed
	}
	opSpeed := &text.DrawOptions{}
	opSpeed.GeoM.Translate(screenWidth-110, 10)
	opSpeed.ColorScale.ScaleWithColor(color.RGBA{100, 200, 255, 255})
	text.Draw(screen, fmt.Sprintf("SPEED: %dms", currentSPD), uiFace, opSpeed)

	if g.isPaused && !g.gameOver {
		vector.DrawFilledRect(screen, 0, 0, screenWidth, screenHeight, color.RGBA{0, 0, 0, 150}, false)
		pauseFace := &text.GoTextFace{Source: g.fontFace, Size: 32}
		pop := &text.DrawOptions{}
		pop.GeoM.Translate(screenWidth/2-60, screenHeight/2-20)
		pop.ColorScale.ScaleWithColor(color.RGBA{255, 215, 0, 255})
		text.Draw(screen, "PAUSED", pauseFace, pop)
	}

	if g.gameOver {
		vector.DrawFilledRect(screen, 0, 0, screenWidth, screenHeight, color.RGBA{0, 0, 0, 190}, false)

		goFace := &text.GoTextFace{Source: g.fontFace, Size: 36}
		goOp := &text.DrawOptions{}
		goOp.GeoM.Translate(screenWidth/2-110, screenHeight/2-40)
		goOp.ColorScale.ScaleWithColor(color.RGBA{230, 50, 50, 255})
		text.Draw(screen, "GAME OVER", goFace, goOp)

		hintFace := &text.GoTextFace{Source: g.fontFace, Size: 14}
		hintOp := &text.DrawOptions{}
		hintOp.GeoM.Translate(screenWidth/2-125, screenHeight/2+15)
		hintOp.ColorScale.ScaleWithColor(color.RGBA{200, 200, 200, 255})
		text.Draw(screen, "PRESS 'SPACE' TO RESTART", hintFace, hintOp)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Snake Game with Textures, Auto-scaling & Rotation")

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
