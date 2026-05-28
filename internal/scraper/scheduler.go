package scraper

import (
	"context"
	"log/slog"
	"time"

	"financial-sentiment-backend/internal/database"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron          *cron.Cron
	repo          *database.Repository
	rssScraper    *RSSScraper
	socialScraper *SocialScraper
}

func NewScheduler(repo *database.Repository, rss *RSSScraper, social *SocialScraper) *Scheduler {
	// ใช้ cron.New แบบระบุวินาทีได้ด้วย (Seconds field optional) เพื่อความละเอียด
	return &Scheduler{
		cron:          cron.New(cron.WithSeconds()),
		repo:          repo,
		rssScraper:    rss,
		socialScraper: social,
	}
}

// Start เคลื่อนไหวระบบอัตโนมัติเบื้องหลัง
func (s *Scheduler) Start() {
	// 🎯 1. ตั้งเวลาให้บ็อตวิ่งไปดึงข่าวสาร RSS ทุกๆ เที่ยงคืน
	// รูปแบบ Cron: "วินาที นาที ชั่วโมง วัน เดือน วันในสัปดาห์"
	_, err := s.cron.AddFunc("0 0 0 * * *", func() {
		slog.Info("⏰ [Cron Job] Automatically starting RSS Scraper pipeline...")
		s.executeRSSScrape()
	})
	if err != nil {
		slog.Error("❌ Failed to schedule RSS Cron Job", "error", err)
	}

	// 🎯 2. ตั้งเวลาให้บ็อตจำลองโซเชียลทำงานทุกๆ 30 นาที
	// _, err = s.cron.AddFunc("0 */30 * * * *", func() {
	// 	slog.Info("⏰ [Cron Job] Automatically starting Social Mocking data pipeline...")
	// 	s.executeSocialScrape()
	// })
	// if err != nil {
	// 	slog.Error("❌ Failed to schedule Social Cron Job", "error", err)
	// }

	// สั่งให้เครื่องจักรตารางเวลาเริ่มทำงานแบบ Async เบื้องหลัง
	s.cron.Start()
	slog.Info("🤖 Background Job Scheduler is now live and waiting for triggers...")
}

// Stop ปิดระบบเมื่อเซิร์ฟเวอร์โดนสั่งปิด
func (s *Scheduler) Stop() {
	s.cron.Stop()
	slog.Info("🛑 Background Job Scheduler stopped gracefully.")
}

func (s *Scheduler) executeRSSScrape() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	assets, err := s.repo.GetAllAssets()
	if err != nil {
		slog.Error("❌ [Cron] Failed to fetch assets for RSS scrape", "error", err)
		return
	}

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

	totalSaved := 0
	for _, url := range targetURLs {
		totalSaved += s.rssScraper.FetchNews(ctx, url, assets)
	}
	slog.Info("✅ [Cron] RSS Automated Scrape finished", "total_harvested", totalSaved)
}

func (s *Scheduler) executeSocialScrape() {
	assets, err := s.repo.GetAllAssets()
	if err != nil {
		slog.Error("❌ [Cron] Failed to fetch assets for Social mock", "error", err)
		return
	}

	totalSaved := s.socialScraper.ScrapeSocial(assets)
	slog.Info("✅ [Cron] Social Media Automated Mock finished", "total_saved", totalSaved)
}
