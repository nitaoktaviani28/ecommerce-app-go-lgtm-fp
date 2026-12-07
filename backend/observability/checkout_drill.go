package observability

import (
	"log"
	"math"
	"os"
	"sync/atomic"
)

// Drill skenario checkout gagal (bagian pembayaran).
// Aktif hanya dengan SIMULATE_CHECKOUT_ISSUE=true:
//   - setiap pembayaran membebani CPU ±100 ms (terlihat di flamegraph payment-service)
//   - setiap request pembayaran ke-3 gagal dengan 504 (gateway timeout simulasi)
// Karena gagal sebelum data disimpan, pembayaran yang gagal tidak tercatat.

var simulateCheckoutIssue = os.Getenv("SIMULATE_CHECKOUT_ISSUE") == "true"

var checkoutRequestCount int64

// burnSink menyimpan hasil burnPaymentCPU agar tidak dioptimasi hilang oleh compiler.
var burnSink float64

// ApplyPaymentDrill menjalankan drill pembayaran untuk satu request.
// Mengembalikan false jika pembayaran ini sengaja dibuat gagal.
//
// Pemakaian di handler:
//
//	if !observability.ApplyPaymentDrill() {
//	    w.WriteHeader(http.StatusGatewayTimeout)
//	    return
//	}
func ApplyPaymentDrill() bool {
	if !simulateCheckoutIssue {
		return true
	}

	n := atomic.AddInt64(&checkoutRequestCount, 1)
	// Hasil disimpan ke variabel global agar compiler tidak membuang perhitungan ini.
	burnSink = burnPaymentCPU()

	if n%3 == 0 {
		log.Printf("[DRILL] ERROR simulated payment gateway timeout (request #%d)", n)
		return false
	}
	return true
}

// burnPaymentCPU melakukan perhitungan berat supaya CPU naik dan muncul sebagai hot function.
// Hasilnya dikembalikan agar kompilator tidak membuang loop ini.
func burnPaymentCPU() float64 {
	s := 0.0
	for i := 1; i <= 20000000; i++ {
		s += math.Sqrt(float64(i))
	}
	return s
}
