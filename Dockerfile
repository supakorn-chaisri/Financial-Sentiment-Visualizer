# ==========================================
# ขั้นตอนที่ 1: Stage สำหรับการคอมไพล์โค้ด (Build Stage)
# ==========================================
FROM golang:1.22-alpine AS builder

# ติดตั้งอุปกรณ์จำเป็นสำหรับระบบปฏิบัติการ Alpine
RUN apk update && apk add --no-cache git ca-certificates

# กำหนดโฟลเดอร์ทำงานหลักข้างใน Container
WORKDIR /app

# คัดลอกไฟล์จัดการไลบรารีเข้ามาติดตั้งก่อนเพื่อความเร็วในการแคช (Cache Optimization)
COPY go.mod go.sum ./
RUN go mod download

# คัดลอกซอร์สโค้ดทั้งหมดในโปรเจกต์ตามเข้ามา
COPY . .

# สั่งคอมไพล์โค้ด Go ให้กลายเป็นไฟล์ Execute เพียวๆ ตัวเดียว (ชื่อไฟล์ main)
# ปิด CGO เพื่อความเข้ากันได้ขั้นสูงสุดบน Alpine และรีดขนาดไฟล์ให้เล็กที่สุด
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main ./cmd/server/main.go

# ==========================================
# ขั้นตอนที่ 2: Stage สำหรับการรันจริง (Production Stage)
# ==========================================
# ใช้ภาพพื้นหลังที่เป็นลินุกซ์ขนาดจิ๋ว ปลอดภัยสูงมาก (Scratch หรือ Alpine)
FROM alpine:3.19

WORKDIR /app

# คัดลอกใบรับรองความปลอดภัยสำหรับยิงคุยกับภายนอก (เช่น คุยกับ Gemini / Supabase ผ่าน https)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# ดึงเฉพาะไฟล์ที่คอมไพล์เสร็จแล้ว (ไฟล์ main) มาใช้งาน ตัวซอร์สโค้ด Go เดิมจะถูกทิ้งไว้ข้างหลังหมด
COPY --from=builder /app/main .

# (ตัวเลือกเพิ่มเติม) คัดลอกโฟลเดอร์ไฟล์ Migration ตารางดีบีติดไปด้วย
COPY --from=builder /app/db/migrations ./db/migrations

# ประกาศบอกคลาวด์ว่าแอปของเราจะเปิดช่องพอร์ต 8080
EXPOSE 8080

# คำสั่งสั่งให้เซิร์ฟเวอร์เริ่มทำงานทันทีเมื่อ Container สตาร์ท
CMD ["./main"]