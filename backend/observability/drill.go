package observability

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"sync/atomic"
)

// Drill untuk simulasi observability (CPU hotspot, memory hotspot, error acak).
// Semua kode simulasi tinggal di package ini, supaya main.go aplikasi tidak perlu
// berisi logika simulasi. Aktif hanya lewat env var:
//   SIMULATE_LOAD_ISSUE=true   → CPU hotspot + error 500 tiap request ke-4
//   SIMULATE_HEAVY_IMAGE=true  → generate & encode gambar 2000x2000 tiap request

// DrillItem adalah data minimum yang dibutuhkan drill dari sebuah item aplikasi.
type DrillItem struct {
	Name  string
	Price float64
}

var (
	simulateLoadIssue  = os.Getenv("SIMULATE_LOAD_ISSUE") == "true"
	simulateHeavyImage = os.Getenv("SIMULATE_HEAVY_IMAGE") == "true"
	drillRequestCount  int64
)

// ApplyLoadDrill menjalankan drill yang aktif untuk satu request.
// Mengembalikan false jika request ini sengaja dibuat gagal.
//
// Pemakaian di handler:
//
//	if !observability.ApplyLoadDrill(items) {
//	    w.WriteHeader(http.StatusInternalServerError)
//	    return
//	}
func ApplyLoadDrill(items []DrillItem) bool {
	if simulateHeavyImage {
		total := 0
		for _, it := range items {
			total += renderDrillImage(it)
		}
		log.Printf("[DRILL] processed %d full-size product images (%d bytes)", len(items), total)
	}

	if !simulateLoadIssue {
		return true
	}

	n := atomic.AddInt64(&drillRequestCount, 1)
	if n%2 == 0 {
		rankDrill(items)
	}
	if n%4 == 0 {
		log.Printf("[DRILL] ERROR simulated overload while ranking products (request #%d)", n)
		return false
	}
	return true
}

// rankDrill melakukan perhitungan O(n^3) yang sengaja boros CPU,
// supaya muncul sebagai hot function di flamegraph Pyroscope.
func rankDrill(items []DrillItem) {
	scores := make([]float64, len(items))
	for round := 0; round < 300000; round++ {
		for i, p := range items {
			for j := range items {
				scores[i] += (p.Price + float64(len(p.Name)+j)) / 3.14159
			}
		}
	}
	_ = scores
}

// renderDrillImage mensimulasikan penyajian satu foto produk resolusi penuh:
// alokasi RGBA 2000x2000 (~16 MB) lalu encode ke PNG.
// Perbaikan yang benar: resize sekali ke thumbnail (mis. 400x400) lalu cache.
func renderDrillImage(it DrillItem) int {
	const size = 2000
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{uint8(x + len(it.Name)), uint8(y), uint8(x ^ y), 255})
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Len()
}
