package middleware

import (
	"log/slog"
	"net/http"
	"os"
)

// AuthMiddleware ทำหน้าที่ตรวจหน้าต่างกุญแจรหัสลับ
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. คัดกรอง Method: ถ้าหน้าบ้านยิงมาแค่ GET (ดูข้อมูลหุ้นธรรมดา) ให้เดินผ่านไปได้เลย
		if r.Method == "GET" || r.Method == "OPTIONS" {
			next.ServeHTTP(w, r)
			return
		}

		// 2. ดึงค่ารหัสลับที่ถูกต้องจากไฟล์ .env
		expectedAPIKey := os.Getenv("APP_API_KEY")
		if expectedAPIKey == "" {
			slog.Error("❌ SECURITY ALERT: APP_API_KEY is not set in .env file")
			http.Error(w, `{"error": "Internal security configuration missing"}`, http.StatusInternalServerError)
			return
		}

		// 3. ดักจับค่ากุญแจที่หน้าบ้านแนบมาใน Header ชื่อ X-API-Key
		clientAPIKey := r.Header.Get("X-API-Key")

		// 4. ตรวจสอบความถูกต้อง
		if clientAPIKey == "" || clientAPIKey != expectedAPIKey {
			slog.Warn("🔒 UNAUTHORIZED ATTEMPT LOCKED OUT",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_ip", r.RemoteAddr,
			)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized) // ส่งรหัส 401
			w.Write([]byte(`{"error": "Unauthorized access. Valid X-API-Key header is required to mutate data."}`))
			return
		}

		// ถ้ารหัสถูกต้อง ให้เดินผ่านประตูเข้าไปหา Handler ตัวจริงได้
		next.ServeHTTP(w, r)
	})
}
