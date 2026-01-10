# Manty DLP

개인정보 탐지 및 보호를 위한 Go 기반 DLP(Data Loss Prevention) 솔루션입니다.

## 주요 기능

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

## 실행

### 기본 실행
```bash
./manty-dlp
```

### 옵션 설정
```bash
# 포트 변경
./manty-dlp -port :9090

# OCR 비활성화
./manty-dlp -ocr=false

# OCR 언어 설정
./manty-dlp -ocr-lang "kor+eng+jpn"
```

### 실행 옵션
| 옵션 | 기본값 | 설명 |
|------|--------|------|
| `-port` | `:8080` | 서버 포트 |
| `-ocr` | `true` | OCR 활성화 여부 |
| `-ocr-lang` | `kor+eng` | OCR 언어 설정 |

## API 엔드포인트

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
```

**요청:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/file \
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
```

**요청:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/files \
  -F "files=@doc1.txt" \
  -F "files=@doc2.pdf"
```

**응답 예시:**
```json
{
  "success": true,
  "data": {
    "files": [
      {
        "found": true,
        "count": 2,
        "results": [...],
        "file_name": "doc1.txt",
        "file_type": "text",
        "file_size": 1024
      },
      {
        "found": false,
        "count": 0,
        "results": [],
        "file_name": "doc2.pdf",
        "file_type": "pdf",
        "file_size": 51200
      }
    ],
    "total_files": 2,
    "process_time": 250
  }
}
```

## API 테스트

### 테스트 스크립트 실행
```bash
# 실행 권한 부여
chmod +x test/test_api.sh

# 테스트 실행 (서버가 실행 중이어야 함)
./test/test_api.sh

# 다른 서버 주소로 테스트
./test/test_api.sh http://192.168.1.100:8080
```

### OCR 이미지 테스트

OCR 테스트를 위해 먼저 테스트용 이미지를 생성해야 합니다:

```bash
# ImageMagick 설치 (macOS)
brew install imagemagick

# 테스트 이미지 생성
chmod +x samples/generate_test_images.sh
./samples/generate_test_images.sh
```

생성되는 이미지 파일:
- `ocr_rrn.png` - 주민등록번호 포함 이미지
- `ocr_card.png` - 신용카드 정보 포함 이미지
- `ocr_email.png` - 이메일 포함 이미지
- `ocr_mixed.png` - 복합 개인정보 이미지
- `ocr_korean.png` - 한글 텍스트 이미지
- `ocr_no_pii.png` - 개인정보 없는 이미지

**이미지 OCR 스캔:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/file \
  -F "file=@samples/ocr_rrn.png"
```

### curl 예제

**텍스트 스캔:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/text \
  -H "Content-Type: application/json" \
  -d '{"text": "주민번호: 800101-1234567, 이메일: test@example.com"}'
```

**파일 스캔:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/file \
  -F "file=@samples/sample_pii.txt"
```

**이미지 OCR 스캔:**
```bash
curl -X POST http://localhost:8080/api/v1/scan/file \
  -F "file=@samples/ocr_mixed.png"
```

## 프로젝트 구조

```
manty-dlp/
├── main.go                 # 애플리케이션 진입점
├── go.mod                  # Go 모듈 정의
├── go.sum                  # 의존성 체크섬
├── Makefile                # 빌드 스크립트
├── README.md               # 프로젝트 문서
├── api/
│   ├── router.go           # API 라우터 설정
│   ├── handlers/
│   │   ├── health.go       # 헬스 체크 핸들러
│   │   └── scan.go         # 스캔 핸들러
│   └── middleware/
│       └── logging.go      # 로깅 미들웨어
├── config/
│   └── config.go           # 설정 관리
├── detector/
│   ├── detector.go         # PII 탐지 엔진
│   ├── patterns/
│   │   ├── korean.go       # 한국 PII 패턴
│   │   └── global.go       # 글로벌 PII 패턴
│   └── validators/
│       ├── luhn.go         # Luhn 알고리즘
│       ├── rrn.go          # 주민등록번호 검증
│       └── iban.go         # IBAN 검증
├── models/
│   ├── pii.go              # PII 타입 정의
│   ├── request.go          # 요청 모델
│   └── response.go         # 응답 모델
├── parser/
│   ├── manager.go          # 파서 관리자
│   ├── parser.go           # 파서 인터페이스
│   ├── text.go             # 텍스트 파서
│   ├── pdf.go              # PDF 파서
│   ├── office.go           # Office 문서 파서
│   ├── hwp.go              # 한글 문서 파서
│   └── ocr.go              # OCR 파서
├── samples/                    # 테스트용 샘플 파일
│   ├── sample_pii.txt          # 기본 개인정보 샘플
│   ├── sample_card.txt         # 신용카드 정보 샘플
│   ├── sample_mixed.txt        # 복합 개인정보 샘플
│   ├── sample_korean.txt       # 한국 개인정보 샘플
│   ├── sample_no_pii.txt       # 개인정보 없는 샘플
│   ├── generate_test_images.sh # OCR 테스트 이미지 생성 스크립트
│   ├── ocr_rrn.png             # (생성됨) 주민등록번호 이미지
│   ├── ocr_card.png            # (생성됨) 신용카드 이미지
│   ├── ocr_email.png           # (생성됨) 이메일 이미지
│   ├── ocr_mixed.png           # (생성됨) 복합 정보 이미지
│   ├── ocr_korean.png          # (생성됨) 한글 텍스트 이미지
│   └── ocr_no_pii.png          # (생성됨) 개인정보 없는 이미지
└── test/
    └── test_api.sh             # API 테스트 스크립트 (OCR 포함)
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

## 라이선스

MIT License