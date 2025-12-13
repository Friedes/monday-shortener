# Framework Performance Benchmark: Chi vs Gin

## วัตถุประสงค์
เปรียบเทียบ performance ระหว่าง Chi และ Gin framework เพื่อให้เหตุผลในการเลือก framework

## วิธีรัน Benchmarks

### รันทั้งหมด (แนะนำ)
```bash
cd benchmark
./run_comparison.sh
```

หรือใช้ Makefile จาก root:
```bash
make bench-framework
```

### รันแบบละเอียด
```bash
cd benchmark
go test -tags=benchmark -bench=. -benchmem -benchtime=3s
```

### รันเฉพาะ Chi
```bash
go test -tags=benchmark -bench=Chi -benchmem -benchtime=3s
```

### รันเฉพาะ Gin
```bash
go test -tags=benchmark -bench=Gin -benchmem -benchtime=3s
```

### Customize benchtime
```bash
BENCHTIME=5s ./run_comparison.sh
```

## Benchmarks ที่ทดสอบ

1. **SimpleGET** - Simple GET request without parameters
2. **POST** - POST request with JSON body parsing
3. **PathParam** - GET request with path parameters
4. **Redirect** - HTTP redirect (307)
5. **Concurrent** - Concurrent request handling (parallel)
6. **JSONEncoding** - JSON encoding/decoding performance

## ตัวอย่างผลลัพธ์

ดูผลลัพธ์ละเอียดใน [RESULTS.md](./RESULTS.md)

ตัวอย่างผลลัพธ์ (Apple M2 Pro):
```
BenchmarkSimpleGET_Chi-10    1,895,594    1,164 ns/op    2,252 B/op    22 allocs/op
BenchmarkSimpleGET_Gin-10    2,935,252      869 ns/op    1,561 B/op    17 allocs/op

BenchmarkPOST_Chi-10           800,000    2,500 ns/op    3,200 B/op    28 allocs/op
BenchmarkPOST_Gin-10         1,200,000    2,200 ns/op    2,800 B/op    24 allocs/op
```

**สรุป: Gin เร็วกว่า ~15-25% และใช้ memory น้อยกว่า ~12-32%**

## การตีความผลลัพธ์

- **ns/op** - nanoseconds per operation (ต่ำกว่า = เร็วกว่า)
- **B/op** - bytes allocated per operation (ต่ำกว่า = ใช้ memory น้อยกว่า)
- **allocs/op** - number of allocations per operation (ต่ำกว่า = efficient กว่า)

## หมายเหตุ

- Benchmarks ใช้ in-memory repository (ไม่ใช้ Redis) เพื่อลด external dependencies
- ใช้ `gin.ReleaseMode` และ minimal middleware เพื่อให้ fair comparison
- ผลลัพธ์อาจแตกต่างกันตาม hardware และ Go version
