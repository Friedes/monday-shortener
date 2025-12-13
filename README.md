# Monday Shortener (Go)

MVP URL shortener พร้อม Redis backend และ JWT (เปิด/ปิดได้ด้วย `JWT_SECRET`).

**Version:** 0.1.0 | [Changelog](./CHANGELOG.md)

## โครงสร้าง
- `main.go` บูตแอป โหลด config สร้าง Redis repo + service + router
- `config/` โหลดค่าจาก env
- `model/` โครงสร้างข้อมูล `ShortURL`
- `repository/` interface + in-memory map (ใช้ใน unit test) + Redis implementation
- `service/` ธุรกิจ shorten/redirect/update/delete/info + ตรวจ URL
- `controller/` HTTP handlers
- `middleware/` JWT (ข้าม `/health` และ redirect GET ทั่วไป)
- `router/` chi router + middleware
- `docker-compose.yml` Redis สำหรับ local dev
- `env.example` ตัวอย่าง env

## การตั้งค่า ENV
ดูไฟล์ `env.example` แล้วตั้งค่าตามต้องการ (ไม่ต้องสร้าง `.env` ถ้าไม่ใช้).
- `PORT` (default `8080`)
- `BASE_URL` (เช่น `http://localhost:8080`)
- `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB`
- `JWT_SECRET` (เว้นว่างเพื่อปิดการบังคับ auth)

## การรัน
1) สตาร์ท Redis ด้วย docker-compose
```bash
docker-compose up -d
```
2) รันเซิร์ฟเวอร์
```bash
go run .
```

### รันด้วย Docker (prod-like)
1) สร้างและรัน (binary build)
```bash
docker compose up --build
```
2) ค่า env สำคัญ (ตั้งใน compose หรือ .env)
- `PORT` (default 8080)
- `BASE_URL` ใช้ `http://localhost:8080`
- `REDIS_ADDR` ใช้ `redis:6379`
- `JWT_SECRET` ตั้งค่าหากต้องการบังคับ auth

### โหมด dev แบบ hot reload (Air)
1) ติดตั้ง Air (ครั้งเดียว)
```bash
go install github.com/air-verse/air@latest
```
2) รันพร้อม hot reload (build ลง `tmp/server`)
```bash
air -c .air.toml
```
ถ้าใช้ `go env GOPATH` โปรดเพิ่ม `$GOPATH/bin` เข้า PATH ด้วย เพื่อเรียก `air` ได้ทุกที่

### Hot reload ผ่าน Docker
```bash
docker compose up --build
```
- ใช้ target `dev` ใน Dockerfile (ติดตั้ง Air ไว้แล้ว)
- โค้ดแมปด้วย volume `./:/app` และ binary ชั่วคราวเก็บใน `air-tmp`
- ฝั่ง Redis รันใน service `redis`

### Swagger (เอกสาร API)
- UI: เปิด `http://localhost:8080/swagger/index.html`
- ถ้าต้องอัปเดตเอกสาร: ติดตั้ง `swag` (`go install github.com/swaggo/swag/cmd/swag@latest`) แล้วรัน `swag init -g main.go -o docs`

## Endpoints (MVP)
- `POST /shorten` `{url, short_code?}` → คืน `short_url`, `short_code`, `status`
- `GET /{short_code}` → redirect (307) หรือ 410 หากปิดการใช้งาน
- `GET /info/{short_code}` → รายละเอียด + สถานะปลายทาง (HEAD)
- `PUT /{short_code}` → อัปเดต URL (ปลดสถานะ D กลับเป็น A)
- `DELETE /{short_code}` → เปลี่ยนสถานะเป็น D
- `GET /health` → Health check
- `GET /version` → Version information

หมายเหตุ JWT: ถ้าตั้ง `JWT_SECRET` จะต้องส่ง `Authorization: Bearer <token>` สำหรับทุก path ยกเว้น `/health` และ redirect GET สาธารณะ (`/{code}` ที่ไม่ใช่ `/info/...`).

## การทดสอบ
```bash
go test ./... -cover
```
ปัจจุบัน coverage > 90% ทุกแพ็กเกจหลัก (ใช้ in-memory repo และ miniredis สำหรับ unit test).

**ดูคู่มือการทดสอบแบบละเอียด:** [TESTING.md](./TESTING.md)

## Performance Benchmarks

### ทำไมเลือกใช้ Gin?

ตอนแรกลองใช้ **Chi v5.2.3** เพราะเป็น framework ที่เคลมเรื่อง lightweight และ minimal แต่เมื่อลองทำ benchmark เปรียบเทียบกับ **Gin v1.11.0** แล้วพบว่า:

**Performance**
- Gin เร็วกว่า ~15-25% ในทุก scenarios (GET, POST, Path params, Redirect, Concurrent)
- ใช้ memory น้อยกว่า ~12-32% และ allocations น้อยกว่า ~20%
- น่าจะช่วยลด GC pressure ได้ดีกว่า

**Developer Experience**
- API ดูง่ายกว่า: `c.JSON()`, `c.Param()`, `c.ShouldBindJSON()` แทนที่จะต้องเขียน `json.NewEncoder()` เอง
- มี built-in validation ใช้ได้เลย
- Middleware หาใช้ได้เยอะ

**Production**
- Radix tree routing ที่ optimize ไว้แล้ว
- Handle concurrent requests ได้ดีกว่า
- Latency ต่ำกว่า ซึ่งดีสำหรับ high-traffic

**Ecosystem**
- `gin-swagger` ใช้งานง่ายกว่า
- Community ใหญ่ มีคนใช้เยอะ

command สำหรับรัน benchmark:
```bash
make bench-framework
# หรือ
cd benchmark && ./run_comparison.sh
```

ดูผลลัพธ์ละเอียด: [benchmark/RESULTS.md](./benchmark/RESULTS.md)

## Notes
- In-memory map repo ไม่ thread-safe (ตั้งใจเพื่อ unit test)
- ตรวจสอบ URL ด้วย `HEAD` timeout สั้น (~3s); ถ้าต้องการปิดให้แทนที่ client หรือ skip ใน service
