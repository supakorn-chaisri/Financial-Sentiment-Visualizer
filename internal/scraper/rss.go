package scraper

import (
	"context"
	"strings"
	"time"

	"financial-sentiment-backend/internal/database"

	"github.com/mmcdole/gofeed"
)

type RSSScraper struct {
	repo *database.Repository
	fp   *gofeed.Parser
}

func NewRSSScraper(repo *database.Repository) *RSSScraper {
	return &RSSScraper{
		repo: repo,
		fp:   gofeed.NewParser(),
	}
}

// FetchNews วิ่งไปอ่านข่าวจาก URL และทำการจับคู่เข้ากับหุ้นตามคีย์เวิร์ด
func (s *RSSScraper) FetchNews(ctx context.Context, url string, assets []map[string]interface{}) int {
	feed, err := s.fp.ParseURLWithContext(url, ctx)
	if err != nil {
		return 0
	}

	savedCount := 0
	for _, item := range feed.Items {
		// นำหัวข้อข่าวและเนื้อหามายุบรวมกันเพื่อตรวจหาคำค้นหา
		fullText := item.Title + " " + item.Description

		// วนลูปเช็คว่าตรงกับหุ้นตัวไหนที่เราสนใจไหม
		for _, asset := range assets {
			ticker := asset["ticker"].(string) // เช่น "OR", "KTC"
			name := asset["name"].(string)     // เช่น "Krungthai Card"

			// ถ้าข่าวพูดถึงชื่อย่อหุ้น หรือชื่อเต็มบริษัท
			if strings.Contains(strings.ToUpper(fullText), ticker) || strings.Contains(fullText, name) {
				postedAt := time.Now()
				if item.PublishedParsed != nil {
					postedAt = *item.PublishedParsed
				}

				// บันทึกลงฐานข้อมูล Supabase
				err := s.repo.SaveRawFeed(
					asset["id"].(int),
					"rss_feed", // แหล่งที่มา (Source Platform)
					feed.Title, // ชื่อสำนักข่าว (Author)
					fullText,   // ข้อความ/เนื้อหาข่าวสาร (Content)
					postedAt,   // วันเวลาที่ข่าวออกจริง (Posted At)
				)
				if err == nil {
					savedCount++
				}
			}
		}
	}
	return savedCount
}
