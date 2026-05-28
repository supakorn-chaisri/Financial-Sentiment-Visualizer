package config

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

// NewDB สร้างการเชื่อมต่อและกำหนดค่า Connection Pool ขั้นสูง
func NewDB(dataSourceName string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		return nil, err
	}

	// ทดสอบ Ping ตัวฐานข้อมูลเพื่อให้ชัวร์ว่าติดต่อได้จริง
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// 🛠️ ปรับตั้งค่า Connection Pooling ในอุดมคติสำหรับ Supabase สเกลเริ่มต้น

	// 1. กำหนดจำนวนท่อเชื่อมต่อที่เปิดสแตนบายค้างไว้ได้สูงสุด (Maximum Open Connections)
	db.SetMaxOpenConns(25)

	// 2. กำหนดจำนวนท่อเชื่อมต่อที่ว่างงานแล้วให้นอนรอใน Pool ได้สูงสุด (Maximum Idle Connections)
	db.SetMaxIdleConns(5)

	// 3. กำหนดอายุสูงสุดของท่อเชื่อมต่อหนึ่งท่อ หากเกินเวลานี้ Go จะปิดท่อแล้วสร้างใหม่เมื่อต้องการ
	db.SetConnMaxLifetime(5 * time.Minute)

	// 4. กำหนดเวลาสูงสุดที่ท่อเชื่อมต่อหนึ่งท่อจะว่างงานได้ หากเกินเวลานี้จะโดนปิดเพื่อคืนทรัพยากร
	db.SetConnMaxIdleTime(2 * time.Minute)

	return db, nil
}
