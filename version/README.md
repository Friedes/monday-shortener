# Version Package

Package นี้ใช้เก็บ version information ของแอปพลิเคชัน

## วิธีใช้งาน

### ดู Version ใน Runtime
```go
import "mondayshortener/version"

// แสดง version string
fmt.Println(version.String())
// Output: Monday Shortener 0.1.0 (built 2025-12-13T15:30:00Z, commit abc123, go1.25.5)

// ดู version info object
info := version.Get()
fmt.Printf("Version: %s\n", info.Version)
```

### Build ด้วย Version Information

เมื่อ build binary จะ inject build date และ git commit อัตโนมัติ:

```bash
make build
# หรือ
make build-prod
```

### Build แบบ Manual

```bash
VERSION="0.1.0"
BUILD_DATE=$(date '+%Y-%m-%d %H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD)

go build -ldflags \
  "-X mondayshortener/version.BuildDate=$BUILD_DATE \
   -X mondayshortener/version.GitCommit=$GIT_COMMIT" \
  -o bin/monday .
```

### เปลี่ยน Version

แก้ไข `Version = "0.1.0"` ใน `version/version.go` แล้ว build ใหม่

## Fields

- **Version**: Semantic version (MAJOR.MINOR.PATCH)
- **BuildDate**: Date format (YYYY-MM-DD HH:MM:SS)
- **GitCommit**: Short git commit hash
- **GoVersion**: Go runtime version

## Development Mode

ถ้า build ด้วย `go run .` หรือ `go build` โดยไม่ใช้ ldflags:
- BuildDate จะเป็น "dev"
- GitCommit จะเป็น "dev"

## API Endpoint

Version information สามารถดูได้ผ่าน API:
```bash
curl http://localhost:8080/version
```

Response:
```json
{
  "version": "0.1.0",
  "build_date": "2025-12-13 15:30:00",
  "git_commit": "abc123",
  "go_version": "go1.25.5"
}
```
