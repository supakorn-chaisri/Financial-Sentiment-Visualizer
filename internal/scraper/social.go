package scraper

import (
	"fmt"
	"math/rand"
	"time"

	"financial-sentiment-backend/internal/database"
)

type SocialScraper struct {
	repo *database.Repository
}

func NewSocialScraper(repo *database.Repository) *SocialScraper {
	return &SocialScraper{repo: repo}
}

// ScrapeSocial จำลองสุ่มสร้างคอมเมนต์จากโซเชียลมีเดีย
func (s *SocialScraper) ScrapeSocial(assets []map[string]interface{}) int {
	authors := []string{"Trader_Pro", "CryptoManiac", "ValueInvestor99", "StockHunter", "MaengMao_Trader"}

	// พูลประโยคจำลองอารมณ์ตลาดที่จะสุ่มหยิบมาใช้
	templates := []string{
		"หุ้น %s วอลลุ่มเริ่มเข้าแล้ว แนวรับเอาอยู่ น่าตามต่อมากๆ ครับ",
		"ส่วนตัวคิดว่า %s ราคาขึ้นมาแพงเกินไปแล้ว P/E สูงเกินไป เสี่ยงติดดอย",
		"เก็บสะสม %s ไปเรื่อยๆ ถือยาวเอาปันผล 3-4%% ต่อปี สบายใจสุดแล้ว",
		"ประกาศงบไตรมาสนี้ของ %s ออกมาต่ำกว่าคาด มีแววโดนทุบหนักแน่ๆ เทขายก่อนดีกว่า",
		"วันนี้ราคา %s วิ่งนิ่งๆ ทรงๆ ไม่มีอะไรตื่นเต้น ถือรอต่อไป",
	}

	savedCount := 0

	// สุ่มหยิบหุ้นมาสร้างข้อมูลจำลอง
	for _, asset := range assets {
		// สร้าง 1-2 คอมเมนต์ต่อหุ้นตัวนั้นๆ
		loops := rand.Intn(2) + 1
		for i := 0; i < loops; i++ {
			author := authors[rand.Intn(len(authors))]
			template := templates[rand.Intn(len(templates))]
			randomPastTime := time.Now().Add(-time.Duration(rand.Intn(72)) * time.Hour) // สุ่มเวลาโพสต์ย้อนหลัง 0-72 ชั่วโมง

			// ประกอบร่างข้อความ เช่น "หุ้น OR วอลลุ่มเริ่มเข้าแล้ว..."
			content := fmt.Sprintf(template, asset["ticker"].(string))

			err := s.repo.SaveRawFeed(
				asset["id"].(int),
				"social_media", // แหล่งที่มา (Source Platform)
				author,         // ชื่อผู้โพสต์จำลอง (Author)
				content,        // ข้อความคอมเมนต์ (Content)
				randomPastTime, // วันเวลาที่โพสต์สุ่มย้อนหลัง (Posted At)
			)
			if err == nil {
				savedCount++
			}
		}
	}
	return savedCount
}
