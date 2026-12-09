package ui

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// perfRun is a reproducible performance check, enabled by GOSIC_PERF=<s>.
// With vsync off it measures three phases of s seconds each — the welcome
// screen, a still work, and the work panned continuously at 2× zoom, as a
// drag would — prints frames per second for each, then quits.
type perfRun struct {
	phaseSecs float64
	t         float64
	phase     int
	frames    int
	worst     float64
	work      []float64 // CPU ms per frame: Update + Draw
	start     time.Time
	results   []string
}

// begin and end bracket one frame's work on the game loop.
func (p *perfRun) begin() { p.start = time.Now() }
func (p *perfRun) end() {
	if p.t > perfWarmup && !p.start.IsZero() {
		p.work = append(p.work, float64(time.Since(p.start).Microseconds())/1000)
	}
}

const perfWarmup = 0.5

var perfPhases = []string{"bienvenida", "obra quieta", "obra desplazándose (2×)"}

func newPerfRun() *perfRun {
	v, err := strconv.ParseFloat(os.Getenv("GOSIC_PERF"), 64)
	if err != nil || v <= 0 {
		return nil
	}
	ebiten.SetVsyncEnabled(false)
	return &perfRun{phaseSecs: v}
}

// step advances the run; it returns ebiten.Termination when done.
func (p *perfRun) step(a *App) error {
	if a.w == 0 {
		return nil
	}
	p.t += a.dt
	if p.t > perfWarmup { // the first half second loads and caches
		p.frames++
		p.worst = max(p.worst, a.dt)
	}
	if p.phase == 2 {
		// A continuous drag: the view follows the hand every frame.
		v := &a.view
		_, _, sw, sh := a.stage()
		v.tZoom, v.zoom = 2, 2
		v.tPanX = math.Sin(p.t*2.5) * sw * 0.25
		v.tPanY = math.Cos(p.t*1.7) * sh * 0.15
		v.panX, v.panY = v.tPanX, v.tPanY
	}
	if p.t < p.phaseSecs+perfWarmup {
		return nil
	}
	sort.Float64s(p.work)
	avg, p99 := 0.0, 0.0
	if n := len(p.work); n > 0 {
		for _, w := range p.work {
			avg += w
		}
		avg /= float64(n)
		p99 = p.work[min(n-1, n*99/100)]
	}
	p.results = append(p.results, fmt.Sprintf("%-26s %6.0f fps   CPU por frame %5.2f ms (p99 %5.2f)   peor frame %5.1f ms",
		perfPhases[p.phase], float64(p.frames)/(p.t-perfWarmup), avg, p99, p.worst*1000))
	p.t, p.frames, p.worst, p.work = 0, 0, 0, nil
	p.phase++
	switch p.phase {
	case 1:
		a.loadSample()
	case 3:
		for _, r := range p.results {
			fmt.Println(r)
		}
		return ebiten.Termination
	}
	return nil
}
