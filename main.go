package main
import ("math/rand";"time";t "github.com/nsf/termbox-go")

type p struct{ x, y int } // The "Singularity" Struct

func main() {
	t.Init(); defer t.Close(); w, h := t.Size()
	s, f, d := []p{{w/2, h/2}}, p{rand.Intn(w), rand.Intn(h)}, p{1, 0}
	k := map[t.Key]p{t.KeyArrowUp:{0,-1}, t.KeyArrowDown:{0,1}, t.KeyArrowLeft:{-1,0}, t.KeyArrowRight:{1,0}}
	c := make(chan t.Event); go func() { for { c <- t.PollEvent() } }()

	for {
		select {
		case e := <-c:
			if e.Key == t.KeyEsc { return }
			if n, ok := k[e.Key]; ok && (n.x+d.x != 0 || n.y+d.y != 0) { d = n }
		default:
			n := p{s[0].x + d.x, s[0].y + d.y}
			if n.x < 0 || n.y < 0 || n.x >= w || n.y >= h { return }
			for _, b := range s { if n == b { return } }
			
			s = append([]p{n}, s...)
			if n == f { f = p{rand.Intn(w), rand.Intn(h)} } else { s = s[:len(s)-1] }

			t.Clear(0, 0); t.SetCell(f.x, f.y, 'O', 2, 0)
			for _, b := range s { t.SetCell(b.x, b.y, '■', 3, 0) }
			t.Flush(); time.Sleep(70 * time.Millisecond)
		}
	}
}
