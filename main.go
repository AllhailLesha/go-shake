package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 320
	screenHeight = 240
	tileSize     = 5
)

func main() {
	game := &Game{
		snake:    newSnake(),
		food:     newFood(),
		gameOver: false,
		ticks:    0,
		speed:    10,
		score:    0,
	}
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Snake Game")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

}

type Point struct {
	X, Y int
}

type Snake struct {
	Body        []Point
	Direction   Point
	GrowCounter int
}

type Food struct {
	Position Point
}

type Game struct {
	snake    *Snake
	food     *Food
	score    int
	gameOver bool
	ticks    int
	speed    int
}

func newSnake() *Snake {
	return &Snake{
		Body: []Point{
			{X: screenWidth / tileSize / 2, Y: screenHeight / tileSize / 2},
			{X: screenWidth/tileSize/2 - 1, Y: screenHeight / tileSize / 2},
			{X: screenWidth/tileSize/2 - 2, Y: screenHeight / tileSize / 2},
		},
		Direction: Point{X: 1, Y: 0},
	}
}

func (snake *Snake) moveSnake() {

	// создание новой головы
	head := Point{
		X: snake.Body[0].X + snake.Direction.X,
		Y: snake.Body[0].Y + snake.Direction.Y,
	}

	snake.Body = append([]Point{head}, snake.Body...)
	if snake.GrowCounter > 0 {
		// чето схавала змея
		snake.GrowCounter--
	} else {
		snake.Body = snake.Body[:len(snake.Body)-1]
	}
}

func newFood() *Food {
	return &Food{
		Position: Point{
			X: rand.Intn(screenWidth / tileSize),
			Y: rand.Intn(screenHeight / tileSize),
		},
	}
}

func (g *Game) Update() error {
	if g.gameOver {
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			g.restart()
		}
		return nil
	}

	g.ticks++
	if g.ticks < g.speed {
		return nil // Пропускаем кадр, змея не двигается
	}
	g.ticks = 0
	g.snake.moveSnake()

	// Обработка движения
	if ebiten.IsKeyPressed(ebiten.KeyLeft) && g.snake.Direction.X != 1 {
		g.snake.Direction = Point{X: -1, Y: 0}
	} else if ebiten.IsKeyPressed(ebiten.KeyRight) && g.snake.Direction.X != -1 {
		g.snake.Direction = Point{X: 1, Y: 0}
	} else if ebiten.IsKeyPressed(ebiten.KeyUp) && g.snake.Direction.Y != 1 {
		g.snake.Direction = Point{X: 0, Y: -1}
	} else if ebiten.IsKeyPressed(ebiten.KeyDown) && g.snake.Direction.Y != -1 {
		g.snake.Direction = Point{X: 0, Y: 1}
	}

	// Провека что не врезались в стену
	head := g.snake.Body[0]
	if head.X < 0 || head.X >= screenWidth/tileSize || head.Y < 0 || head.Y >= screenHeight/tileSize {
		g.gameOver = true
		g.speed = 10
	}

	// Провека что не врезались с собой
	for _, p := range g.snake.Body[1:] {
		if head.X == p.X && head.Y == p.Y {
			g.gameOver = true
			g.speed = 10
		}
	}

	// провека съедина ли еда
	if head.X == g.food.Position.X && head.Y == g.food.Position.Y {
		g.score++
		g.snake.GrowCounter++
		g.food = newFood()

		if g.speed > 3 {
			g.speed--
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 255})

	// Отрисовка змеи
	for _, p := range g.snake.Body {
		ebitenutil.DrawRect(screen, float64(p.X*tileSize), float64(p.Y*tileSize), tileSize, tileSize, color.RGBA{0, 255, 0, 255})
	}

	// Отрисовка еды
	ebitenutil.DrawRect(screen, float64(g.food.Position.X*tileSize), float64(g.food.Position.Y*tileSize), tileSize, tileSize, color.RGBA{255, 0, 0, 255})

	face := basicfont.Face7x13

	// текст об окончании игры
	if g.gameOver {
		text.Draw(screen, "You died", face, screenWidth/2-40, screenHeight/2, color.RGBA{255, 0, 0, 255})
		text.Draw(screen, "Press R to restart", face, screenWidth/2-40, screenHeight/2+20, color.RGBA{255, 255, 255, 255})
	}

	// Отрисовка счета
	scoreText := fmt.Sprintf("Score: %d", g.score)
	text.Draw(screen, scoreText, face, 10, screenHeight-10, color.RGBA{255, 255, 255, 255})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) restart() {
	g.snake = newSnake()
	g.food = newFood()
	g.gameOver = false
	g.ticks = 0
	g.speed = 10
	g.score = 0
}
