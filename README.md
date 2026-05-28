# Financial-Sentiment-Visualizer

## Description

Financial-Sentiment-Visualizer เป็น Micro-SaaS ที่พัฒนาเพื่อใช้ในการวิเคราะห์สถานะการลงทุน โดยใช้ AI ในการวิเคราะห์สถานะของข้อความที่เกี่ยวข้อง

## Features

- ดึงข้อมูลสินทรัพย์ทางการเงิน (Assets) และข้อความจากสื่อสังคม/ข่าวสารที่เกี่ยวข้อง
- วิเคราะห์สถานะของข้อความด้วย AI
- แสดงกราฟข้อมูลและสถิติต่างๆ บน Dashboard

## Technologies Used

- Go
- PostgreSQL
- Google GenAI SDK
- Docker
- Alpine Linux
- Cron
- Godotenv

## Getting Started

### Installation

1. Clone the repository.
2. Install dependencies: `go mod tidy`.
3. Configure environment variables in `.env` (refer to `.env.example`).
4. Start the database: `docker-compose up -d db`.
5. Run the application: `go run cmd/main.go` or use Docker: `docker-compose up --build`.

The API will be available at `http://localhost:8080`.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
