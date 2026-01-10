#!/bin/bash

# Manty DLP API 테스트 스크립트
# 사용법: ./test_api.sh [서버주소]

BASE_URL="${1:-http://localhost:8080}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SAMPLES_DIR="${SCRIPT_DIR}/../samples"

# 색상 정의
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}======================================${NC}"
echo -e "${BLUE}   Manty DLP API 테스트${NC}"
echo -e "${BLUE}   서버: ${BASE_URL}${NC}"
echo -e "${BLUE}======================================${NC}"
echo ""

# 1. 헬스 체크
echo -e "${YELLOW}[1] 헬스 체크 (GET /health)${NC}"
echo "-------------------------------------------"
curl -s "${BASE_URL}/health" | jq .
echo ""

# 2. 텍스트 스캔 - 주민등록번호
echo -e "${YELLOW}[2] 텍스트 스캔 - 주민등록번호 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "고객 정보: 홍길동, 주민번호 800101-1234567"
  }' | jq .
echo ""

# 3. 텍스트 스캔 - 신용카드
echo -e "${YELLOW}[3] 텍스트 스캔 - 신용카드번호 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "결제 정보: 카드번호 4532-0123-4567-8901, 유효기간 12/25"
  }' | jq .
echo ""

# 4. 텍스트 스캔 - 이메일
echo -e "${YELLOW}[4] 텍스트 스캔 - 이메일 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "연락처: test@example.com, 담당자 이메일: admin@company.co.kr"
  }' | jq .
echo ""

# 5. 텍스트 스캔 - 휴대폰번호
echo -e "${YELLOW}[5] 텍스트 스캔 - 휴대폰번호 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "긴급 연락처: 010-1234-5678, 사무실: 02-1234-5678"
  }' | jq .
echo ""

# 6. 텍스트 스캔 - 복합 PII
echo -e "${YELLOW}[6] 텍스트 스캔 - 복합 PII (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "신청자 정보\n이름: 김철수\n주민번호: 850215-1234567\n전화: 010-9876-5432\n이메일: chulsoo.kim@email.com\n카드번호: 5432-1234-5678-9012"
  }' | jq .
echo ""

# 7. 텍스트 스캔 - 옵션 사용 (특정 타입만 검출)
echo -e "${YELLOW}[7] 텍스트 스캔 - 옵션: 이메일만 검출 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "이름: 홍길동, 주민번호: 800101-1234567, 이메일: hong@test.com",
    "options": {
      "enabled_types": ["EMAIL"]
    }
  }' | jq .
echo ""

# 8. 텍스트 스캔 - 컨텍스트 포함
echo -e "${YELLOW}[8] 텍스트 스캔 - 컨텍스트 포함 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "고객님의 주민등록번호는 800101-1234567입니다. 확인 부탁드립니다.",
    "options": {
      "include_context": true,
      "context_length": 20
    }
  }' | jq .
echo ""

# 9. 파일 스캔 - 텍스트 파일
if [ -f "${SAMPLES_DIR}/sample_pii.txt" ]; then
  echo -e "${YELLOW}[9] 파일 스캔 - 텍스트 파일 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/sample_pii.txt" | jq .
  echo ""
else
  echo -e "${RED}[9] 파일 스캔 건너뜀 - sample_pii.txt 파일 없음${NC}"
  echo ""
fi

# 10. 다중 파일 스캔
if [ -f "${SAMPLES_DIR}/sample_pii.txt" ] && [ -f "${SAMPLES_DIR}/sample_card.txt" ]; then
  echo -e "${YELLOW}[10] 다중 파일 스캔 (POST /api/v1/scan/files)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/files" \
    -F "files=@${SAMPLES_DIR}/sample_pii.txt" \
    -F "files=@${SAMPLES_DIR}/sample_card.txt" | jq .
  echo ""
else
  echo -e "${RED}[10] 다중 파일 스캔 건너뜀 - 샘플 파일 없음${NC}"
  echo ""
fi

# 11. US SSN 검출
echo -e "${YELLOW}[11] 텍스트 스캔 - 미국 SSN (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "US Customer SSN: 123-45-6789"
  }' | jq .
echo ""

# 12. IBAN 검출
echo -e "${YELLOW}[12] 텍스트 스캔 - IBAN (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "해외 송금 계좌: DE89370400440532013000"
  }' | jq .
echo ""

# 13. IP 주소 검출
echo -e "${YELLOW}[13] 텍스트 스캔 - IP 주소 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "서버 정보: 접속 IP 192.168.1.100, IPv6: 2001:0db8:85a3:0000:0000:8a2e:0370:7334"
  }' | jq .
echo ""

# 14. 사업자등록번호 검출
echo -e "${YELLOW}[14] 텍스트 스캔 - 사업자등록번호 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "거래처 정보: (주)테스트회사, 사업자등록번호: 123-45-67890"
  }' | jq .
echo ""

# 15. 에러 케이스 - 빈 텍스트
echo -e "${YELLOW}[15] 에러 케이스 - 빈 텍스트 (POST /api/v1/scan/text)${NC}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/api/v1/scan/text" \
  -H "Content-Type: application/json" \
  -d '{
    "text": ""
  }' | jq .
echo ""

# ==========================================
# OCR 이미지 스캔 테스트
# ==========================================
echo -e "${BLUE}======================================${NC}"
echo -e "${BLUE}   OCR 이미지 스캔 테스트${NC}"
echo -e "${BLUE}======================================${NC}"
echo ""

# 16. OCR 테스트 - 주민등록번호 이미지
if [ -f "${SAMPLES_DIR}/ocr_rrn.png" ]; then
  echo -e "${YELLOW}[16] OCR 스캔 - 주민등록번호 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_rrn.png" | jq .
  echo ""
else
  echo -e "${RED}[16] OCR 스캔 건너뜀 - ocr_rrn.png 파일 없음${NC}"
  echo -e "${RED}     이미지 생성: ./samples/generate_test_images.sh${NC}"
  echo ""
fi

# 17. OCR 테스트 - 신용카드 이미지
if [ -f "${SAMPLES_DIR}/ocr_card.png" ]; then
  echo -e "${YELLOW}[17] OCR 스캔 - 신용카드 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_card.png" | jq .
  echo ""
else
  echo -e "${RED}[17] OCR 스캔 건너뜀 - ocr_card.png 파일 없음${NC}"
  echo ""
fi

# 18. OCR 테스트 - 이메일 이미지
if [ -f "${SAMPLES_DIR}/ocr_email.png" ]; then
  echo -e "${YELLOW}[18] OCR 스캔 - 이메일 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_email.png" | jq .
  echo ""
else
  echo -e "${RED}[18] OCR 스캔 건너뜀 - ocr_email.png 파일 없음${NC}"
  echo ""
fi

# 19. OCR 테스트 - 복합 정보 이미지
if [ -f "${SAMPLES_DIR}/ocr_mixed.png" ]; then
  echo -e "${YELLOW}[19] OCR 스캔 - 복합 정보 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_mixed.png" | jq .
  echo ""
else
  echo -e "${RED}[19] OCR 스캔 건너뜀 - ocr_mixed.png 파일 없음${NC}"
  echo ""
fi

# 20. OCR 테스트 - 한글 이미지
if [ -f "${SAMPLES_DIR}/ocr_korean.png" ]; then
  echo -e "${YELLOW}[20] OCR 스캔 - 한글 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_korean.png" | jq .
  echo ""
else
  echo -e "${RED}[20] OCR 스캔 건너뜀 - ocr_korean.png 파일 없음${NC}"
  echo ""
fi

# 21. OCR 테스트 - 개인정보 없는 이미지
if [ -f "${SAMPLES_DIR}/ocr_no_pii.png" ]; then
  echo -e "${YELLOW}[21] OCR 스캔 - 개인정보 없는 이미지 (POST /api/v1/scan/file)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/file" \
    -F "file=@${SAMPLES_DIR}/ocr_no_pii.png" | jq .
  echo ""
else
  echo -e "${RED}[21] OCR 스캔 건너뜀 - ocr_no_pii.png 파일 없음${NC}"
  echo ""
fi

# 22. OCR 테스트 - 다중 이미지 스캔
if [ -f "${SAMPLES_DIR}/ocr_rrn.png" ] && [ -f "${SAMPLES_DIR}/ocr_card.png" ]; then
  echo -e "${YELLOW}[22] OCR 다중 스캔 - 여러 이미지 (POST /api/v1/scan/files)${NC}"
  echo "-------------------------------------------"
  curl -s -X POST "${BASE_URL}/api/v1/scan/files" \
    -F "files=@${SAMPLES_DIR}/ocr_rrn.png" \
    -F "files=@${SAMPLES_DIR}/ocr_card.png" \
    -F "files=@${SAMPLES_DIR}/ocr_email.png" | jq .
  echo ""
else
  echo -e "${RED}[22] OCR 다중 스캔 건너뜀 - 이미지 파일 없음${NC}"
  echo ""
fi

echo -e "${GREEN}======================================${NC}"
echo -e "${GREEN}   테스트 완료${NC}"
echo -e "${GREEN}======================================${NC}"