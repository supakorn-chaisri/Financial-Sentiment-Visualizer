package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"financial-sentiment-backend/internal/api"
	"financial-sentiment-backend/internal/config"
	"financial-sentiment-backend/internal/database"
	"financial-sentiment-backend/internal/middleware"
	"financial-sentiment-backend/internal/scraper"
	"financial-sentiment-backend/internal/sentiment"

	"github.com/joho/godotenv"
)

func main() {
	// 1. โหลดไฟล์ .env จาก Root โฟลเดอร์
	// ฟังก์ชันนี้จะมองหาไฟล์ชื่อ .env ในตำแหน่งที่คุณสั่งรันโปรแกรม
	err := godotenv.Load()
	if err != nil {
		// หากไม่มีไฟล์ .env ระบบจะแจ้งเตือน แต่เราจะไม่สั่ง log.Fatal
		// เพราะบน Server จริง (เช่น Render/Railway) เราจะตั้งค่าผ่าน Dashboard แทนการใช้ไฟล์
		log.Println("ℹ No .env file found, reading from system environment variables")
	} else {
		fmt.Println("🚀 0. Loaded environment variables from .env successfully")
	}

	ctx := context.Background()

	// 2. ดึงค่า DATABASE_URL จาก Environment ออกมาใช้งาน
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("❌ DATABASE_URL environmental variable is not set")
	}

	db, err := config.NewDB(connStr)
	if err != nil {
		log.Fatalf("❌ Database connection error: %v", err)
	}
	defer db.Close()
	fmt.Println("🔹 1. Connected to Supabase Database smoothly...")

	repo := database.NewRepository(db)

	// 3. ดึงค่า GEMINI_API_KEY จาก Environment
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ GEMINI_API_KEY environmental variable is not set")
	}

	analyzer, err := sentiment.NewAnalyzer(ctx, apiKey)
	if err != nil {
		log.Fatalf("❌ AI Client initiation error: %v", err)
	}
	fmt.Println("🔹 2. New Google GenAI SDK Engine ready...")

	// ประกาศใช้งานเครื่องมือ Scrapers ต่างๆ
	rssWorker := scraper.NewRSSScraper(repo)
	socialWorker := scraper.NewSocialScraper(repo)

	// ประกอบเครื่องจักรจับเวลา (Scheduler)
	jobScheduler := scraper.NewScheduler(repo, rssWorker, socialWorker)
	jobScheduler.Start()
	// สำหรับ Production ที่ดี: สั่งปิด Scheduler เมื่อเซิร์ฟเวอร์หลักโดนสั่งปิด (Graceful Shutdown)
	defer jobScheduler.Stop()

	// สร้างเครื่องมือ API Handler ที่จะรับคำขอจากหน้าบ้าน
	apiHandler := api.NewHandler(repo, rssWorker, socialWorker, analyzer)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/assets", apiHandler.GetAssets)
	// ใช้รูปแบบปลายทาง /api/assets/ เพื่อให้สามารถแนบไอดีตามหลังต่อได้
	mux.HandleFunc("/api/assets/", apiHandler.GetSentiment)
	mux.HandleFunc("/api/scraper/run", apiHandler.RunScraper)
	mux.HandleFunc("/api/sentiment/analyze", apiHandler.TriggerAIAnalysis)

	mux.HandleFunc("/api/assets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			apiHandler.CreateAsset(w, r)
		} else {
			apiHandler.GetAssets(w, r)
		}
	})
	mux.HandleFunc("/api/assets/", func(w http.ResponseWriter, r *http.Request) {
		// เช็คความลึกของ URL เพื่อแยกแยะระหว่างดึงข้อมูลเซนติเมนต์ กับ สั่งแก้ไข/ลบหุ้น
		parts := strings.Split(r.URL.Path, "/")

		// กรณีเป็นรูปแบบ /api/assets/:id/sentiment (ความยาวชิ้นส่วนเท่ากับ 5)
		if len(parts) >= 5 && parts[4] == "sentiment" {
			apiHandler.GetSentiment(w, r)
			return
		}

		// กรณีเป็นรูปแบบ /api/assets/:id (ความยาวชิ้นส่วนน้อยกว่า เพื่อแก้ไขหรือลบ)
		apiHandler.HandleAssetByID(w, r)
	})

	// ตั้งค่า Slog ให้พ่นเป็น JSON ตั้งแต่เปิดเซิร์ฟเวอร์
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// โค้ดสร้างสิทธิ์การเข้าถึง Middleware เดิม...

	// 🛡️ เกราะป้องกันแบบ Step-by-Step (Middleware Chaining)
	// ชั้นในสุด (1) -> ตัวนำเส้นทาง (mux)
	// ชั้นถัดมา (2) -> ล็อกกุญแจตรวจสอบ API Key (AuthMiddleware)
	// ชั้นถัดมา (3) -> เบรกความเร็วทราฟฟิก (RateLimitMiddleware)
	// ชั้นนอกสุด (4) -> จับพิกัดข้อผิดพลาดและเขียน Log สรุปผล (ErrorLoggerMiddleware)

	authHandler := middleware.AuthMiddleware(mux)
	rateLimitedHandler := middleware.RateLimitMiddleware(authHandler)
	protectedHandler := middleware.ErrorLoggerMiddleware(rateLimitedHandler)

	port := ":8080"

	slog.Info("🚀 API Server is driving fine with Full Security & Rate Limiter", "port", port)
	if err := http.ListenAndServe(port, protectedHandler); err != nil {
		log.Fatalf("❌ Server failed to spin up: %v", err)
	}

	fmt.Println("🏁 Execution finished.")
}
