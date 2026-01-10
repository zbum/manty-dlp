# Manty DLP

개인정보 탐지 및 보호를 위한 Go 기반 멀티테넌트 DLP(Data Loss Prevention) SaaS 솔루션입니다.

## 주요 기능

### 멀티테넌트 지원
- 테넌트별 독립적인 API Key 관리
- 테넌트별 탐지 규칙 커스터마이징
- 테넌트별 일일 스캔 한도 설정

### 관리자 콘솔
- 웹 기반 관리자 UI (`/admin`)
- Super Admin / Tenant Admin 역할 분리
- 테넌트 관리 (생성, 수정, 삭제)
- 탐지 로그 조회 및 분석

### 한국 개인정보 탐지
- **주민등록번호** (KOREAN_RRN) - Luhn 알고리즘 및 생년월일 유효성 검증
- **외국인등록번호** (KOREAN_FOREIGNER_REG)
- **운전면허번호** (KOREAN_DRIVER_LICENSE)
- **여권번호** (KOREAN_PASSPORT)
- **휴대폰번호** (KOREAN_PHONE)
- **건강보험번호** (KOREAN_HEALTH_INSUR)
- **사업자등록번호** (KOREAN_BIZ_REG)

### 글로벌 개인정보 탐지
- **신용카드번호** (CREDIT_CARD) - Luhn 알고리즘 검증
- **이메일** (EMAIL)
- **미국 사회보장번호** (US_SSN)
- **IPv4 주소** (IPV4)
- **IPv6 주소** (IPV6)
- **IBAN** (IBAN) - 국제은행계좌번호

### 파일 형식 지원
- 텍스트 파일 (.txt)
- PDF 문서 (.pdf)
- Word 문서 (.docx)
- Excel 문서 (.xlsx)
- 한글 문서 (.hwp)
- OCR 지원 (이미지에서 텍스트 추출)

## 설치

### 사전 요구사항
- Go 1.21 이상
- MySQL 8.0 이상
- (선택) Redis (캐싱 기능 사용 시)
- (선택) Tesseract OCR (이미지 OCR 기능 사용 시)

### 빌드

```bash
# 의존성 설치
go mod tidy

# 빌드
go build -o manty-dlp

# 또는 Makefile 사용
make build
```

## 설정

### 환경변수 설정

`.env.example` 파일을 복사하여 `.env` 파일을 생성합니다:

```bash
cp .env.example .env
```

### 환경변수 목록

| 변수명 | 기본값 | 설명 |
|--------|--------|------|
| **Server** |||
| `SERVER_PORT` | `:8080` | 서버 포트 |
| `SERVER_READ_TIMEOUT` | `30` | 읽기 타임아웃 (초) |
| `SERVER_WRITE_TIMEOUT` | `30` | 쓰기 타임아웃 (초) |
| **Database** |||
| `DB_HOST` | `localhost` | MySQL 호스트 |
| `DB_PORT` | `3306` | MySQL 포트 |
| `DB_USER` | `root` | MySQL 사용자 |
| `DB_PASSWORD` | `` | MySQL 비밀번호 |
| `DB_NAME` | `manty_dlp` | 데이터베이스 이름 |
| `DB_MAX_OPEN_CONNS` | `25` | 최대 열린 연결 수 |
| `DB_MAX_IDLE_CONNS` | `5` | 최대 유휴 연결 수 |
| `DB_CONN_MAX_LIFETIME` | `5` | 연결 최대 수명 (분) |
| **Redis** |||
| `REDIS_ENABLED` | `true` | Redis 활성화 여부 |
| `REDIS_HOST` | `localhost` | Redis 호스트 |
| `REDIS_PORT` | `6379` | Redis 포트 |
| `REDIS_PASSWORD` | `` | Redis 비밀번호 |
| `REDIS_DB` | `0` | Redis DB 번호 |
| **OCR** |||
| `OCR_ENABLED` | `true` | OCR 활성화 여부 |
| `OCR_LANGUAGE` | `kor+eng` | OCR 언어 설정 |
| `OCR_DATA_PATH` | `` | Tesseract 데이터 경로 |
| **Detector** |||
| `DETECTOR_KOREAN_PII` | `true` | 한국 PII 탐지 활성화 |
| `DETECTOR_GLOBAL_PII` | `true` | 글로벌 PII 탐지 활성화 |
| `DETECTOR_MIN_CONFIDENCE` | `0.7` | 최소 신뢰도 |
| **Admin** |||
| `ADMIN_API_KEY` | `admin-secret-key` | 관리자 API Key |

## 데이터베이스 설정

### 데이터베이스 생성

```sql
CREATE DATABASE manty_dlp CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 마이그레이션 실행

```bash
# 테이블 생성
mysql -u root -p manty_dlp < migrations/001_tenants.sql
mysql -u root -p manty_dlp < migrations/002_admins.sql
mysql -u root -p manty_dlp < migrations/003_tenant_name_unique.sql
mysql -u root -p manty_dlp < migrations/004_detection_logs.sql
```

## 실행

```bash
# .env 파일 설정 후 실행
./manty-dlp

# 또는 환경변수 직접 지정
DB_PASSWORD=mypassword ./manty-dlp
```

### 명령줄 옵션

```bash
# 포트 변경
./manty-dlp -port :9090

# OCR 비활성화
./manty-dlp -ocr=false

# OCR 언어 설정
./manty-dlp -ocr-lang "kor+eng+jpn"
```

## 관리자 콘솔

### 접속
브라우저에서 `http://localhost:8080/admin` 으로 접속합니다.

### 기본 관리자 계정
- **이메일**: `admin@manty.io`
- **비밀번호**: `admin123`

### 관리자 역할

| 역할 | 권한 |
|------|------|
| Super Admin | 모든 테넌트 관리, 관리자 관리, 시스템 설정 |
| Tenant Admin | 할당된 테넌트만 관리 |

### 주요 메뉴
- **Dashboard**: 전체 현황 요약
- **Tenants**: 테넌트 관리
- **System Rules**: 탐지 규칙 조회
- **Detection Logs**: 탐지 이력 조회
- **Admins**: 관리자 관리 (Super Admin 전용)

### 스크린샷

**테넌트 상세 화면** - 테넌트별 API Key 관리 및 탐지 규칙 설정

![Admin Console - Tenant Details](img.png)

## API 엔드포인트

### 인증

모든 API 요청에는 `X-API-Key` 헤더가 필요합니다:

```bash
curl -H "X-API-Key: your-tenant-api-key" http://localhost:8080/api/v1/scan/text
```

### 헬스 체크

```
GET /health
```

**응답 예시:**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "version": "1.0.0",
    "features": {
      "korean_pii": true,
      "global_pii": true,
      "pdf_parser": true,
      "word_parser": true,
      "excel_parser": true,
      "hwp_parser": true,
      "ocr": true
    }
  }
}
```

### 텍스트 스캔

```
POST /api/v1/scan/text
Content-Type: application/json
X-API-Key: your-api-key
```

**요청 본문:**
```json
{
  "text": "고객 정보: 홍길동, 주민번호 800101-1234567",
  "options": {
    "enabled_types": ["KOREAN_RRN", "EMAIL"],
    "disabled_types": [],
    "include_context": true,
    "context_length": 20
  }
}
```

**응답 예시:**
```json
{
  "success": true,
  "data": {
    "found": true,
    "count": 1,
    "results": [
      {
        "type": "KOREAN_RRN",
        "value": "800101-1234567",
        "masked": "800101-*******",
        "position": {
          "start": 18,
          "end": 32
        },
        "confidence": 0.95,
        "context": "주민번호 800101-1234567"
      }
    ]
  }
}
```

### 파일 스캔

```
POST /api/v1/scan/file
Content-Type: multipart/form-data
X-API-Key: your-api-key
```

**요청:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/file \
  -H "X-API-Key: your-api-key" \
  -F "file=@document.pdf"
```

**응답 예시:**
```json
{
  "success": true,
  "data": {
    "found": true,
    "count": 3,
    "results": [...],
    "file_name": "document.pdf",
    "file_type": "pdf",
    "file_size": 102400,
    "process_time_ms": 150
  }
}
```

### 다중 파일 스캔

```
POST /api/v1/scan/files
Content-Type: multipart/form-data
X-API-Key: your-api-key
```

**요청:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/files \
  -H "X-API-Key: your-api-key" \
  -F "files=@doc1.txt" \
  -F "files=@doc2.pdf"
```

### 탐지 규칙 API

```bash
# 시스템 규칙 조회
GET /api/v1/rules/system

# 시스템 규칙 설정 변경
PUT /api/v1/rules/system/:code

# 커스텀 규칙 조회
GET /api/v1/rules/custom

# 커스텀 규칙 생성
POST /api/v1/rules/custom

# 커스텀 규칙 수정
PUT /api/v1/rules/custom/:code

# 커스텀 규칙 삭제
DELETE /api/v1/rules/custom/:code

# 커스텀 규칙 테스트
POST /api/v1/rules/custom/test
```

## 프로젝트 구조

```
manty-dlp/
├── main.go                     # 애플리케이션 진입점
├── go.mod                      # Go 모듈 정의
├── go.sum                      # 의존성 체크섬
├── Makefile                    # 빌드 스크립트
├── README.md                   # 프로젝트 문서
├── .env.example                # 환경변수 템플릿
├── .env                        # 환경변수 (gitignore)
├── api/
│   ├── router.go               # API 라우터 설정
│   ├── handlers/
│   │   ├── health.go           # 헬스 체크 핸들러
│   │   ├── scan.go             # 스캔 핸들러
│   │   ├── tenant.go           # 테넌트 핸들러
│   │   └── rule.go             # 규칙 핸들러
│   └── middleware/
│       ├── logging.go          # 로깅 미들웨어
│       ├── cors.go             # CORS 미들웨어
│       └── auth.go             # 인증 미들웨어
├── config/
│   └── config.go               # 설정 관리 (.env 로드)
├── detector/
│   ├── detector.go             # PII 탐지 엔진
│   ├── tenant_detector.go      # 테넌트별 탐지기
│   ├── patterns/
│   │   ├── korean.go           # 한국 PII 패턴
│   │   └── global.go           # 글로벌 PII 패턴
│   └── validators/
│       ├── luhn.go             # Luhn 알고리즘
│       ├── rrn.go              # 주민등록번호 검증
│       └── iban.go             # IBAN 검증
├── internal/
│   ├── admin/
│   │   ├── repository.go       # 관리자 DB 접근
│   │   └── service.go          # 관리자 서비스
│   ├── tenant/
│   │   ├── repository.go       # 테넌트 DB 접근
│   │   └── service.go          # 테넌트 서비스
│   ├── rule/
│   │   ├── repository.go       # 규칙 DB 접근
│   │   └── service.go          # 규칙 서비스
│   └── detectionlog/
│       ├── repository.go       # 탐지 로그 DB 접근
│       └── service.go          # 탐지 로그 서비스
├── models/
│   ├── pii.go                  # PII 타입 정의
│   ├── request.go              # 요청 모델
│   ├── response.go             # 응답 모델
│   ├── tenant.go               # 테넌트 모델
│   ├── admin.go                # 관리자 모델
│   └── detection_log.go        # 탐지 로그 모델
├── parser/
│   ├── manager.go              # 파서 관리자
│   ├── parser.go               # 파서 인터페이스
│   ├── text.go                 # 텍스트 파서
│   ├── pdf.go                  # PDF 파서
│   ├── office.go               # Office 문서 파서
│   ├── hwp.go                  # 한글 문서 파서
│   └── ocr.go                  # OCR 파서
├── pkg/
│   ├── database/
│   │   └── mysql.go            # MySQL 연결
│   └── cache/
│       └── redis.go            # Redis 캐시
├── web/
│   ├── handlers/
│   │   └── admin.go            # 웹 핸들러
│   └── templates/
│       ├── layout/             # 레이아웃 템플릿
│       └── admin/              # 관리자 페이지 템플릿
├── migrations/
│   ├── 001_tenants.sql         # 테넌트 테이블
│   ├── 002_admins.sql          # 관리자 테이블
│   ├── 003_tenant_name_unique.sql
│   └── 004_detection_logs.sql  # 탐지 로그 테이블
├── samples/                    # 테스트용 샘플 파일
└── test/
    └── test_api.sh             # API 테스트 스크립트
```

## 에러 코드

| 코드 | 설명 |
|------|------|
| `INVALID_REQUEST` | 잘못된 요청 형식 |
| `EMPTY_TEXT` | 빈 텍스트 입력 |
| `NO_FILE` | 파일이 업로드되지 않음 |
| `NO_FILES` | 파일들이 업로드되지 않음 |
| `UNSUPPORTED_FILE` | 지원하지 않는 파일 형식 |
| `READ_ERROR` | 파일 읽기 오류 |
| `PARSE_ERROR` | 파일 파싱 오류 |
| `UNAUTHORIZED` | 인증 실패 |
| `FORBIDDEN` | 권한 없음 |

## 라이선스

MIT License
