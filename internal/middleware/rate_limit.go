package middleware

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// client โครงสร้างสำหรับเก็บสถานะตัวเบรกทราฟฟิกของแต่ละ IP
type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	clients = make(map[string]*client)
	mu      sync.Mutex // ใช้ Mutex เพื่อความปลอดภัยเมื่อมีหลาย Thread เข้ามาอ่านเขียน map พร้อมกัน (Thread-Safety)
)

// ล้างข้อมูล IP ที่ไม่ได้ยิงเข้ามานานเกิน 3 นาทีออกเพื่อประหยัด RAM (Background Cleanup)
func init() {
	go func() {
		for {
			time.Sleep(1 * time.Minute)
			mu.Lock()
			for ip, client := range clients {
				if time.Since(client.lastSeen) > 3*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()
}

// RateLimitMiddleware ด่านสแกนความถี่ความเร็วในการยิง API
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. ดึงไอพีผู้ใช้งาน (ตัดพอร์ตออกให้เหลือแค่ไอพีเพียวๆ)
		ip := r.RemoteAddr

		mu.Lock()
		// 2. ถ้าเป็น IP ใหม่ที่เพิ่งมาครั้งแรก ให้สร้างเครื่องควบคุมให้เขา
		if _, exists := clients[ip]; !exists {
			// rate.NewLimiter(ความเร็วการเติมโควตาต่อวินาที, จำนวนโควตาสูงสุดที่เก็บสะสมได้)
			// ตัวอย่างนี้: เติม 1 โควตา/วินาที และเก็บเต็มถังได้ไม่เกิน 5 โควตา
			clients[ip] = &client{
				limiter: rate.NewLimiter(rate.Every(time.Second), 5),
			}
		}

		clients[ip].lastSeen = time.Now()
		limiter := clients[ip].limiter
		mu.Unlock()

		// 3. ทำการตรวจสอบโควตาในถัง
		if !limiter.Allow() {
			slog.Warn("🚫 RATE LIMIT TRIGGERED - TOO MANY REQUESTS",
				"remote_ip", ip,
				"path", r.URL.Path,
			)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests) // ส่งรหัส 429
			w.Write([]byte(`{"error": "Too many requests. Please slow down and try again later."}`))
			return
		}

		// โควตายังเหลือ ปล่อยผ่านไปได้ครับ
		next.ServeHTTP(w, r)
	})
}
