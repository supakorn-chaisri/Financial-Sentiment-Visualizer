package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// responseWriter struct พิเศษสำหรับดักจับ Status Code เพราะปกติ http.ResponseWriter ของ Go จะไม่ยอมบอกว่าเขียนสถานะอะไรออกไป
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK} // ค่าเริ่มต้นเป็น 200
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// ErrorLoggerMiddleware ควบคุมการเก็บ Log ทราฟฟิก และดักจับจุดพังของระบบ
func ErrorLoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newResponseWriter(w)

		// 🛡️ ดักจับ Panic ป้องกันเซิร์ฟเวอร์ดับ (Crash Recovery)
		defer func() {
			if err := recover(); err != nil {
				duration := time.Since(start)

				// พ่น Log ข้อพังระดับร้ายแรงสุด (FATAL/ERROR) พร้อม Stack Trace ว่าบรรทัดไหนพัง
				slog.Error("⚡ SERVER PANIC RECOVERED",
					"level", "FATAL",
					"method", r.Method,
					"path", r.URL.Path,
					"error", fmt.Sprintf("%v", err),
					"duration_ms", duration.Milliseconds(),
					"stack_trace", string(debug.Stack()), // บอกพิกัดโค้ดบรรทัดที่ทำพัง
				)

				// ส่งข้อความปลอบใจกลับไปหาหน้าบ้าน Next.js ไม่ให้หน้าเว็บค้าง
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "Internal server error occurred. Our engineers are notified."}`))
			}
		}()

		// ส่งงานไปให้ Handler ตัวจริง (เช่น GetAssets, RunScraper) ทำงานต่อ
		next.ServeHTTP(rw, r)

		// 📊 บันทึกประวัติหลังจาก Handler ทำงานเสร็จสิ้น (Post-Execution Logging)
		duration := time.Since(start)

		// แยกพ่นระดับความรุนแรงตาม HTTP Status Code
		if rw.statusCode >= 500 {
			// ข้อผิดพลาดจากฝั่ง Server เอง
			slog.Error("❌ HTTP REQUEST FAILED (SERVER ERROR)",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.statusCode,
				"duration_ms", duration.Milliseconds(),
				"remote_ip", r.RemoteAddr,
			)
		} else if rw.statusCode >= 400 {
			// ข้อผิดพลาดจากฝั่งหน้าบ้านส่งค่ามาผิด (เช่น ใส่ ID หุ้นมั่ว)
			slog.Warn("⚠ HTTP REQUEST WARNING (CLIENT ERROR)",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.statusCode,
				"duration_ms", duration.Milliseconds(),
			)
		} else {
			// รันผ่านฉลุย ไร้ปัญหา
			slog.Info("✅ HTTP REQUEST SUCCESS",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.statusCode,
				"duration_ms", duration.Milliseconds(),
			)
		}
	})
}
