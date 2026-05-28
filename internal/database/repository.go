package database

import (
	"database/sql"
	"time"
)

// โครงสร้างให้เก็บ แหล่งที่มา ข้อความ และวันที่โพสต์ ให้ครบถ้วน
type Feed struct {
	ID             int
	AssetID        int
	SourcePlatform string    // แหล่งที่มา (เช่น twitter, rss)
	Author         string    // ชื่อผู้โพสต์
	Content        string    // ข้อความ
	PostedAt       time.Time // วันที่โพสต์
	FetchedAt      time.Time // วันที่ดึงมา
}

// โครงสร้างสำหรับส่งออกข้อมูล Sentiment ร่วมกับข้อมูลฟีด
type SentimentDetail struct {
	Score          int       `json:"score"`
	Label          string    `json:"label"`
	Summary        string    `json:"summary"`
	Content        string    `json:"content"`
	SourcePlatform string    `json:"source_platform"`
	Author         string    `json:"author"`
	PostedAt       time.Time `json:"posted_at"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// 1. ฟังก์ชันดึงฟีดที่ยังไม่ถูกวิเคราะห์ เพื่อเอาเนื้อหาไปส่งให้ AI
func (r *Repository) GetUnanalyzedFeeds(limit int) ([]Feed, error) {
	query := `
		SELECT f.id, f.asset_id, f.source_platform, f.author, f.content, f.posted_at
		FROM social_feeds f
		LEFT JOIN sentiment_results r ON f.id = r.feed_id
		WHERE r.feed_id IS NULL
		ORDER BY f.posted_at DESC
		LIMIT $1;`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.AssetID, &f.SourcePlatform, &f.Author, &f.Content, &f.PostedAt); err != nil {
			return nil, err
		}
		feeds = append(feeds, f)
	}
	return feeds, nil
}

// ฟังก์ชันบันทึกฟีดดิบ (เช็คข้อความซ้ำแยกรายหุ้น)
func (r *Repository) SaveRawFeed(assetID int, source, author, content string, postedAt time.Time) error {
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM social_feeds WHERE asset_id = $1 AND content = $2);`
	err := r.db.QueryRow(checkQuery, assetID, content).Scan(&exists)
	if err != nil {
		return err
	}

	if !exists {
		insertQuery := `
			INSERT INTO social_feeds (asset_id, source_platform, author, content, posted_at)
			VALUES ($1, $2, $3, $4, $5);`
		_, err = r.db.Exec(insertQuery, assetID, source, author, content, postedAt)
		return err
	}
	return nil
}

// บันทึกผลลัพธ์จาก AI ลงฐานข้อมูล
func (r *Repository) SaveSentiment(assetID, feedID, score int, label, summary string) error {
	query := `
		INSERT INTO sentiment_results (asset_id, feed_id, sentiment_score, sentiment_label, ai_summary, analyzed_at)
		VALUES ($1, $2, $3, $4, $5, $6);`

	_, err := r.db.Exec(query, assetID, feedID, score, label, summary, time.Now())
	return err
}

// ฟังก์ชันดึงประวัติเพื่อไปแสดงบนหน้า Dashboard ของ v0
func (r *Repository) GetAssetSentiment(assetID int) ([]SentimentDetail, error) {
	query := `
		SELECT r.sentiment_score, r.sentiment_label, r.ai_summary, f.content, f.source_platform, f.author, f.posted_at
		FROM sentiment_results r
		JOIN social_feeds f ON r.feed_id = f.id
		WHERE r.asset_id = $1
		ORDER BY f.posted_at DESC
		LIMIT 10;`

	rows, err := r.db.Query(query, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []SentimentDetail
	for rows.Next() {
		var d SentimentDetail
		if err := rows.Scan(&d.Score, &d.Label, &d.Summary, &d.Content, &d.SourcePlatform, &d.Author, &d.PostedAt); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	return details, nil
}

// ดึงรายชื่อหุ้นทั้งหมด
func (r *Repository) GetAllAssets() ([]map[string]interface{}, error) {
	query := `SELECT id, ticker, name, asset_type, current_price, dividend_yield, p_e_ratio FROM assets;`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []map[string]interface{}
	for rows.Next() {
		var id int
		var ticker, name, assetType string
		var currentPrice, dividendYield float64
		var pe sql.NullFloat64
		if err := rows.Scan(&id, &ticker, &name, &assetType, &currentPrice, &dividendYield, &pe); err != nil {
			return nil, err
		}

		var peValue interface{} = nil
		if pe.Valid {
			peValue = pe.Float64
		}

		assets = append(assets, map[string]interface{}{
			"id":             id,
			"ticker":         ticker,
			"name":           name,
			"asset_type":     assetType,
			"current_price":  currentPrice,
			"dividend_yield": dividendYield,
			"p_e_ratio":      peValue,
		})
	}
	return assets, nil
}

// HasAssets เช็คว่าในตารางมีข้อมูลหุ้นอยู่แล้วหรือไม่
func (r *Repository) HasAssets() (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM assets;`
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SeedAsset บันทึกหุ้นทีละตัวจาก Go Struct
func (r *Repository) SeedAsset(ticker, name, assetType string, price, divYield, pe float64) error {
	query := `
		INSERT INTO assets (ticker, name, asset_type, current_price, dividend_yield, p_e_ratio)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (ticker) DO NOTHING;` // ถ้ามี ticker นี้อยู่แล้วจะไม่บันทึกซ้ำ

	var peValue interface{} = pe
	if pe == 0 { // จัดการกรณีไม่มีค่า P/E (เช่น กองทุน ETF)
		peValue = nil
	}

	_, err := r.db.Exec(query, ticker, name, assetType, price, divYield, peValue)
	return err
}

// UpdateAsset แก้ไขข้อมูลหุ้นที่มีอยู่แล้วโดยอิงจาก ID
func (r *Repository) UpdateAsset(id int, ticker, name, assetType string, price, divYield, pe float64) error {
	query := `
		UPDATE assets 
		SET ticker = $1, name = $2, asset_type = $3, current_price = $4, dividend_yield = $5, p_e_ratio = $6, updated_at = NOW()
		WHERE id = $7;`

	var peValue interface{} = pe
	if pe == 0 {
		peValue = nil
	}

	_, err := r.db.Exec(query, ticker, name, assetType, price, divYield, peValue, id)
	return err
}

// DeleteAsset ลบหุ้นออกจากระบบ (ผลลัพธ์คือฟีดและ sentiment ย่อยจะโดนลบอัตโนมัติด้วย ON DELETE CASCADE)
func (r *Repository) DeleteAsset(id int) error {
	query := `DELETE FROM assets WHERE id = $1;`
	_, err := r.db.Exec(query, id)
	return err
}
