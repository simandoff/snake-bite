package main

import (
	"math/rand"
	"time"
	t "github.com/nsf/termbox-go"
)

func main() {
	if err := t.Init(); err != nil { panic(err) }
	defer t.Close()

	w, h := t.Size()
	snake := []struct{ x, y int }{{w / 2, h / 2}}
	food := struct{ x, y int }{rand.Intn(w), rand.Intn(h)}
	dx, dy := 1, 0
	queue := make(chan t.Event)

	go func() { for { queue <- t.PollEvent() } }()

	for {
		select {
		case ev := <-queue:
			if ev.Key == t.KeyEsc || ev.Key == t.KeyCtrlC { return }
			if ev.Key == t.KeyArrowUp && dy == 0 { dx, dy = 0, -1 }
			if ev.Key == t.KeyArrowDown && dy == 0 { dx, dy = 0, 1 }
			if ev.Key == t.KeyArrowLeft && dx == 0 { dx, dy = -1, 0 }
			if ev.Key == t.KeyArrowRight && dx == 0 { dx, dy = 1, 0 }
		default:
			nx, ny := snake[0].x+dx, snake[0].y+dy
			if nx < 0 || ny < 0 || nx >= w || ny >= h { return }
			for _, b := range snake { if nx == b.x && ny == b.y { return } }

			snake = append([]struct{ x, y int }{{nx, ny}}, snake...)
			if nx == food.x && ny == food.y {
				food.x, food.y = rand.Intn(w), rand.Intn(h)
			} else {
				snake = snake[:len(snake)-1]
			}

			t.Clear(t.ColorDefault, t.ColorDefault)
			t.SetCell(food.x, food.y, 'O', t.ColorRed, t.ColorDefault)
			for _, b := range snake { t.SetCell(b.x, b.y, '■', t.ColorGreen, t.ColorDefault) }
			t.Flush()
			time.Sleep(70 * time.Millisecond)
		}
	}
}
