# คู่มือการทดสอบ Monday Shortener

## วิธีที่ 1: รันแบบ Local (แนะนำสำหรับ dev)

### Step 1: ตรวจสอบ Prerequisites
```bash
# ตรวจสอบ Go version (ต้อง >= 1.25)
go version

# ตรวจสอบ Docker (สำหรับ Redis)
docker --version
docker compose version
```

### Step 2: สตาร์ท Redis
```bash
# สตาร์ท Redis ด้วย docker-compose (แยก service)
docker compose up -d redis

# ตรวจสอบว่า Redis รันอยู่
docker compose ps
# หรือ
redis-cli ping  # ควรได้ "PONG"
```

### Step 3: ตั้งค่า Environment (Optional)
```bash
# คัดลอก env.example เป็น .env (ถ้าต้องการ customize)
cp env.example .env

# แก้ไข .env ตามต้องการ (หรือใช้ค่า default)
# - PORT=8080
# - BASE_URL=http://localhost:8080
# - REDIS_ADDR=localhost:6379
# - REDIS_PASSWORD=
# - REDIS_DB=0
# - JWT_SECRET=  # เว้นว่างเพื่อปิด JWT
```

### Step 4: รันแอปพลิเคชัน

**ตัวเลือก A: รันแบบปกติ**
```bash
go run .
```

**ตัวเลือก B: รันแบบ Hot Reload (แนะนำ)**
```bash
# ติดตั้ง Air (ครั้งเดียว)
go install github.com/air-verse/air@latest

# รันด้วย Air
air -c .air.toml
# หรือใช้ Makefile
make dev
```

### Step 5: ทดสอบ Health Check
```bash
# เปิด terminal ใหม่ แล้วรัน
curl http://localhost:8080/health

# ควรได้: {"status":"ok"}
```

### Step 6: ทดสอบ API ผ่าน Swagger UI
```bash
# เปิดเบราว์เซอร์ไปที่
http://localhost:8080/swagger/index.html
```

### Step 7: ทดสอบ API ด้วย curl

**สร้าง Short URL**
```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'

# Response ตัวอย่าง:
# {"short_url":"http://localhost:8080/abc123","short_code":"abc123","status":"A"}
```

**ดูข้อมูล Short URL**
```bash
# ใช้ short_code จาก response ข้างบน
curl http://localhost:8080/info/abc123
```

**Redirect (ทดสอบในเบราว์เซอร์)**
```bash
# เปิดเบราว์เซอร์ไปที่
http://localhost:8080/abc123
# ควร redirect ไปที่ https://example.com
```

**อัปเดต URL**
```bash
curl -X PUT http://localhost:8080/abc123 \
  -H "Content-Type: application/json" \
  -d '{"url":"https://golang.org"}'
```

**ลบ Short URL**
```bash
curl -X DELETE http://localhost:8080/abc123
```

---

## วิธีที่ 2: รันด้วย Docker (All-in-one)

### Step 1: สร้างและรันทั้งหมด
```bash
# สร้าง images และรัน app + redis พร้อมกัน
docker compose up --build

# หรือรันใน background
docker compose up --build -d
```

### Step 2: ตรวจสอบว่า services รันอยู่
```bash
docker compose ps
# ควรเห็น app และ redis ทั้งสองตัว
```

### Step 3: ดู logs (ถ้ารันใน background)
```bash
# ดู logs ทั้งหมด
docker compose logs -f

# ดู logs เฉพาะ app
docker compose logs -f app
```

### Step 4: ทดสอบ API
```bash
# Health check
curl http://localhost:8080/health

# สร้าง short URL
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

### Step 5: หยุด services
```bash
# หยุดและลบ containers
docker compose down

# หยุดและลบ containers + volumes
docker compose down -v
```

---

## วิธีที่ 3: ทดสอบด้วย JWT Enabled

### Step 1: ตั้งค่า JWT_SECRET
```bash
# สร้าง .env หรือ export
export JWT_SECRET=my-secret-key
# หรือใน .env: JWT_SECRET=my-secret-key
```

### Step 2: รันแอป
```bash
go run .
```

### Step 3: สร้าง JWT Token (ใช้ jwt.io หรือ script)
```bash
# ตัวอย่าง: ใช้ jwt.io
# - Algorithm: HS256
# - Secret: my-secret-key
# - Payload: {"sub":"test","exp":1735689600}
```

### Step 4: ทดสอบ API พร้อม Token
```bash
# สร้าง short URL (ต้องมี token)
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{"url":"https://example.com"}'
```

### Step 5: ทดสอบ Public Endpoints (ไม่ต้องมี token)
```bash
# Health check - ไม่ต้องมี token
curl http://localhost:8080/health

# Redirect - ไม่ต้องมี token
curl -L http://localhost:8080/abc123
```

---

## การทดสอบแบบ Automated

### รัน Unit Tests
```bash
# รันทั้งหมด
go test ./...

# รันพร้อม coverage
go test ./... -cover

# รันเฉพาะ package
go test ./service
```

### รัน Benchmarks
```bash
# รัน benchmarks
go test ./service -bench=. -benchmem

# หรือใช้ Makefile
make bench
```

### รัน Race Detector
```bash
go test -race ./...

# หรือใช้ Makefile
make race
```

### รัน Coverage Report
```bash
# สร้าง coverage report
make coverage

# เปิด HTML report
open coverage/cover.html  # macOS
# หรือ
xdg-open coverage/cover.html  # Linux
```

---

## Troubleshooting

### Redis ไม่เชื่อมต่อ
```bash
# ตรวจสอบว่า Redis รันอยู่
docker compose ps redis

# ตรวจสอบ connection
redis-cli -h localhost -p 6379 ping

# Restart Redis
docker compose restart redis
```

### Port 8080 ถูกใช้งานแล้ว
```bash
# เปลี่ยน PORT ใน .env หรือ export
export PORT=8081

# หรือ kill process ที่ใช้ port 8080
lsof -ti:8080 | xargs kill -9  # macOS/Linux
```

### Swagger ไม่แสดง
```bash
# Regenerate swagger docs
make swag
# หรือ
swag init -g main.go -o docs

# Restart server
```

### Hot Reload ไม่ทำงาน
```bash
# ตรวจสอบว่า Air ติดตั้งแล้ว
which air

# ติดตั้ง Air
go install github.com/air-verse/air@latest

# ตรวจสอบ .air.toml
cat .air.toml
```

---

## Quick Reference

### Makefile Commands
```bash
make help          # ดูคำสั่งทั้งหมด
make dev           # รันด้วย Air hot reload
make run           # go run .
make test          # go test ./...
make bench         # benchmarks
make race          # race detector
make lint          # go vet
make format        # gofmt
make build         # build binary
make build-prod     # build Linux binary
make docker-build   # docker compose build
make up            # docker compose up
make down          # docker compose down
make swag          # regenerate swagger
make coverage      # coverage report
make redis-flush   # flush Redis data
make clean         # clean artifacts
make pre-commit    # run all checks
```

### API Endpoints
- `GET /health` - Health check
- `POST /shorten` - สร้าง short URL
- `GET /{short_code}` - Redirect
- `GET /info/{short_code}` - ดูข้อมูล
- `PUT /{short_code}` - อัปเดต URL
- `DELETE /{short_code}` - ลบ/ปิดการใช้งาน
- `GET /swagger/*` - Swagger UI
