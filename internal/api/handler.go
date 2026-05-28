package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"financial-sentiment-backend/internal/database"
	"financial-sentiment-backend/internal/scraper"
	"financial-sentiment-backend/internal/sentiment"
)

type Handler struct {
	repo       *database.Repository
	rssScraper *scraper.RSSScraper
	//socialScraper *scraper.SocialScraper
	aiAnalyzer *sentiment.Analyzer
}

// โครงสร้างสำหรับรับ Input ตอนแก้ไขข้อมูล (คล้ายกับตอนเพิ่ม)
type AssetInput struct {
	Ticker        string  `json:"ticker"`
	Name          string  `json:"name"`
	AssetType     string  `json:"asset_type"`
	CurrentPrice  float64 `json:"current_price"`
	DividendYield float64 `json:"dividend_yield"`
	PERatio       float64 `json:"p_e_ratio"`
}

func NewHandler(repo *database.Repository, rss *scraper.RSSScraper, social *scraper.SocialScraper, ai *sentiment.Analyzer) *Handler {
	return &Handler{
		repo:       repo,
		rssScraper: rss,
		//socialScraper: social,
		aiAnalyzer: ai,
	}
}

// Middleware ช่วยเปิดระบบ CORS ให้หน้าบ้าน Next.js ยิงเรียกใช้ API ได้สะดวก
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*") // ในโปรดักชันจริงควรเปลี่ยนเป็น URL หน้าบ้านคุณ
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
}

// Endpoint: GET /api/assets
func (h *Handler) GetAssets(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	assets, err := h.repo.GetAllAssets()
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch assets"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(assets)
}

// Endpoint: GET /api/assets/:id/sentiment
func (h *Handler) GetSentiment(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	// ถอดไอดีจาก URL สไตล์เบสิก (เช่น /api/assets/1/sentiment)
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, `{"error": "Bad request"}`, http.StatusBadRequest)
		return
	}

	assetID, err := strconv.Atoi(parts[3])
	if err != nil {
		http.Error(w, `{"error": "Invalid asset ID"}`, http.StatusBadRequest)
		return
	}

	sentimentData, err := h.repo.GetAssetSentiment(assetID)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch sentiment"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(sentimentData)
}

// 🎯 Endpoint ใหม่: POST /api/scraper/run
func (h *Handler) RunScraper(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// 1. ดึงรายชื่อหุ้นปัจจุบันขึ้นมาก่อน
	currentAssets, err := h.repo.GetAllAssets()
	if err != nil {
		http.Error(w, `{"error": "Failed to read assets for scraping"}`, http.StatusInternalServerError)
		return
	}

	// 2. มัดรวมรายชื่อ RSS สำนักข่าวใหญ่ทั้งหมดที่เราต้องการเจาะข้อมูล
	targetURLs := []string{
		// สำนักข่าวไทย
		"https://www.prachachat.net/finance/feed",
		"https://www.matichon.co.th/economy/feed",
		"https://www.thairath.co.th/rss/news/business",
		"https://mgronline.com/rss/stockmarket/",
		"https://www.dailynews.co.th/category/economic/feed/",
		// // สำนักข่าวต่างประเทศ
		"https://finance.yahoo.com/news/rssindex",
		"https://search.cnbc.com/rs/search/combinedseo.xml?partnerId=2000&keywords=finance",
		"https://www.reutersagency.com/feed/?best-topics=business-finance&format=xml",
		"https://feeds.a.dj.com/rss/WSJBusiness.xml",
		"https://feeds.marketwatch.com/marketwatch/topstories/",
		"https://www.ft.com/?format=rss",
		"https://www.investing.com/rss/news.rss",
		"https://www.economist.com/business/rss.xml",
		"http://feeds.feedburner.com/bloomberg/",
		"https://www.forbes.com/business/feed/",
	}

	totalRSSSaved := 0
	// สั่งวนลูปดึงข้อมูลทีละแหล่งข่าวตามลำดับ
	for _, url := range targetURLs {
		rssCount := h.rssScraper.FetchNews(ctx, url, currentAssets)
		totalRSSSaved += rssCount
	}

	// 3. รันระบบจำลองกระแสโซเชียลควบคู่ไปด้วย
	//totalSocialSaved := h.socialScraper.ScrapeSocial(currentAssets)

	// ตอบกลับผลลัพธ์การทำงานออกไปเป็น JSON เพื่อให้หน้าบ้านรู้ว่าช้อนข่าวมาได้เท่าไหร่
	response := map[string]interface{}{
		"status":        "success",
		"rss_harvested": totalRSSSaved,
		"social_saved":  0,
		"message":       "Scraper execution completed successfully.",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// 🎯 [Endpoint ใหม่] POST /api/sentiment/analyze
// สั่งให้ AI ตื่นมาประมวลผลฟีดที่ยังค้างคาอยู่เฉพาะตอนที่กดเรียกเท่านั้น
func (h *Handler) TriggerAIAnalysis(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// 1. ดึงข้อความดิบที่ยังไม่เคยโดนวิเคราะห์ขึ้นมา (จำกัดรอบละ 10 ฟีดเพื่อความปลอดภัยของ Rate Limit)
	feeds, err := h.repo.GetUnanalyzedFeeds(10)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch unanalyzed feeds"}`, http.StatusInternalServerError)
		return
	}

	analyzedCount := 0

	// 2. ส่งข้อความเหล่านั้นเข้าสู่กระบวนการวิเคราะห์ด้วย Gemini ทีละชิ้น
	for _, feed := range feeds {
		result, err := h.aiAnalyzer.AnalyzeText(ctx, feed.Content)
		if err != nil {
			continue // หากฟีดไหนมีปัญหากับ AI ให้ข้ามไปก่อนเพื่อไม่ให้ระบบทั้งหมดหยุดชะงัก
		}

		// บันทึกผลลัพธ์ลง Supabase
		err = h.repo.SaveSentiment(feed.AssetID, feed.ID, result.Score, result.Label, result.Reason)
		if err == nil {
			analyzedCount++
		}
	}

	// 3. ส่งข้อมูลกลับหน้าบ้านเพื่อบอกผลการตัดเกรดของรอบนี้
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "success",
		"feeds_processed": analyzedCount,
		"message":         "AI optimization and analysis completed for this batch.",
	})
}

// 🎯 [Endpoint เดิมที่อัปเดต]: POST /api/assets (เพิ่มหุ้น)
func (h *Handler) CreateAsset(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	var input AssetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	err := h.repo.SeedAsset(input.Ticker, input.Name, input.AssetType, input.CurrentPrice, input.DividendYield, input.PERatio)
	if err != nil {
		http.Error(w, `{"error": "Failed to insert asset"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status": "success", "message": "Asset created successfully"}`))
}

// 🎯 [Endpoint ใหม่]: PUT หรือ DELETE /api/assets/:id
func (h *Handler) HandleAssetByID(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	// ตัดดึงค่า ID จาก URL เช่น /api/assets/5
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, `{"error": "Asset ID is required"}`, http.StatusBadRequest)
		return
	}

	assetID, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, `{"error": "Invalid asset ID"}`, http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "PUT": // ✏️ แก้ไขข้อมูลหุ้น
		var input AssetInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
			return
		}

		err = h.repo.UpdateAsset(assetID, input.Ticker, input.Name, input.AssetType, input.CurrentPrice, input.DividendYield, input.PERatio)
		if err != nil {
			http.Error(w, `{"error": "Failed to update asset"}`, http.StatusInternalServerError)
			return
		}

		w.Write([]byte(`{"status": "success", "message": "Asset updated successfully"}`))

	case "DELETE": // ❌ ลบหุ้นออกจากระบบ
		err = h.repo.DeleteAsset(assetID)
		if err != nil {
			http.Error(w, `{"error": "Failed to delete asset"}`, http.StatusInternalServerError)
			return
		}

		w.Write([]byte(`{"status": "success", "message": "Asset deleted successfully"}`))

	default:
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
