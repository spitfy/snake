package main

import (
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 480
	gridSize     = 20
	gridWidth    = screenWidth / gridSize
	gridHeight   = screenHeight / gridSize
)

// Point представляет ячейку на сетке
type Point struct {
	X, Y int
}

// Direction определяет вектор движения
type Direction Point

var (
	DirUp    = Direction{0, -1}
	DirDown  = Direction{0, 1}
	DirLeft  = Direction{-1, 0}
	DirRight = Direction{1, 0}
)

// Snake описывает состояние змейки
type Snake struct {
	body []Point
	dir  Direction
}

// Game реализует интерфейс ebiten.Game
type Game struct {
	snake    Snake
	food     Point
	gameOver bool
	score    int
	tickChan chan struct{} // Канал для синхронизации игровых тиков
	nextDir  Direction     // Буфер направления для защиты от быстрого двойного нажатия
}

func NewGame() *Game {
	g := &Game{
		// Канал с буфером, чтобы горутина-таймер не блокировалась,
		// если игра временно не успела обработать тик
		tickChan: make(chan struct{}, 1),
	}
	g.reset()

	// Конкурентность (Go-way): запускаем фоновую горутину.
	// Она генерирует "пульс" игры независимо от частоты отрисовки экрана (FPS).
	go func() {
		ticker := time.NewTicker(150 * time.Millisecond) // Скорость игры
		defer ticker.Stop()
		for range ticker.C {
			g.tickChan <- struct{}{} // Отправляем сигнал на шаг змейки
		}
	}()

	return g
}

// reset сбрасывает состояние игры к начальному
func (g *Game) reset() {
	g.snake = Snake{
		body: []Point{{X: 5, Y: 10}, {X: 4, Y: 10}, {X: 3, Y: 10}},
		dir:  DirRight,
	}
	g.nextDir = DirRight
	g.gameOver = false
	g.score = 0
	g.spawnFood()
}

// spawnFood размещает еду на случайной свободной ячейке
func (g *Game) spawnFood() {
	for {
		g.food = Point{
			X: rand.Intn(gridWidth),
			Y: rand.Intn(gridHeight),
		}
		// Проверяем, не спавнится ли еда внутри змейки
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

// Update обрабатывает ввод и обновляет состояние по сигналам из канала
func (g *Game) Update() error {
	if g.gameOver {
		if ebiten.IsKeyPressed(ebiten.KeySpace) {
			g.reset()
		}
		return nil
	}

	// Считывание ввода игрока (поддержка Arrows и WASD)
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

	// Проверяем наличие игрового тика в канале без блокировки основного потока (non-blocking select)
	select {
	case <-g.tickChan:
		g.snake.dir = g.nextDir // Применяем выбранное направление
		g.moveSnake()
	default:
		// Если тика нет, ничего не делаем, ждем следующий кадр Update
	}

	return nil
}

// moveSnake обрабатывает логику шага змейки
func (g *Game) moveSnake() {
	head := g.snake.body[0]
	newHead := Point{
		X: head.X + g.snake.dir.X,
		Y: head.Y + g.snake.dir.Y,
	}

	// Столкновение со стенами
	if newHead.X < 0 || newHead.X >= gridWidth || newHead.Y < 0 || newHead.Y >= gridHeight {
		g.gameOver = true
		return
	}

	// Столкновение с собственным хвостом
	for _, segment := range g.snake.body {
		if newHead == segment {
			g.gameOver = true
			return
		}
	}

	// Добавляем новую голову в начало слайса
	g.snake.body = append([]Point{newHead}, g.snake.body...)

	// Проверка поедания еды
	if newHead == g.food {
		g.score++
		g.spawnFood()
	} else {
		// Если еду не съели, удаляем последний сегмент хвоста (имитация движения)
		g.snake.body = g.snake.body[:len(g.snake.body)-1]
	}
}

// Draw отвечает за визуализацию (вызывается каждый кадр)
func (g *Game) Draw(screen *ebiten.Image) {
	// Фоновое заполнение (темно-серый цвет)
	screen.Fill(color.RGBA{20, 20, 20, 255})

	// Отрисовка еды (красный квадрат)
	vector.FillRect(
		screen,
		float32(g.food.X*gridSize)+1,
		float32(g.food.Y*gridSize)+1,
		float32(gridSize)-2,
		float32(gridSize)-2,
		color.RGBA{230, 50, 50, 255},
		false,
	)

	// Отрисовка змейки (зеленые квадраты)
	for i, segment := range g.snake.body {
		c := color.RGBA{50, 200, 50, 255}
		if i == 0 {
			c = color.RGBA{70, 230, 70, 255} // Выделяем голову чуть более ярким цветом
		}
		vector.FillRect(
			screen,
			float32(segment.X*gridSize)+1,
			float32(segment.Y*gridSize)+1,
			float32(gridSize)-2,
			float32(gridSize)-2,
			c,
			false,
		)
	}

	// Состояние Game Over
	if g.gameOver {
		vector.FillRect(screen, 0, 0, screenWidth, screenHeight, color.RGBA{0, 0, 0, 180}, false)
	}
}

// Layout определяет логическое разрешение окна
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Snake Game (Ebitengine + Go Channels)")

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
