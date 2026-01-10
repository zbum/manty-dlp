#!/bin/bash

# 테스트용 이미지 생성 스크립트
# 필요 조건: ImageMagick (convert 명령어)
#
# 설치 방법:
#   macOS: brew install imagemagick
#   Ubuntu: sudo apt-get install imagemagick
#   CentOS: sudo yum install ImageMagick

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# ImageMagick 설치 확인
if ! command -v convert &> /dev/null; then
    echo "Error: ImageMagick이 설치되어 있지 않습니다."
    echo ""
    echo "설치 방법:"
    echo "  macOS:  brew install imagemagick"
    echo "  Ubuntu: sudo apt-get install imagemagick"
    echo "  CentOS: sudo yum install ImageMagick"
    exit 1
fi

echo "테스트용 이미지 생성 중..."

# 1. 주민등록번호가 포함된 이미지
convert -size 600x200 xc:white \
    -font "Helvetica" -pointsize 24 -fill black \
    -gravity NorthWest \
    -annotate +20+30 "고객 정보" \
    -annotate +20+70 "이름: 홍길동" \
    -annotate +20+110 "주민등록번호: 800101-1234560" \
    -annotate +20+150 "연락처: 010-1234-5678" \
    "${SCRIPT_DIR}/ocr_rrn.png"
echo "  생성됨: ocr_rrn.png (주민등록번호)"

# 2. 신용카드 정보가 포함된 이미지
convert -size 600x200 xc:white \
    -font "Helvetica" -pointsize 24 -fill black \
    -gravity NorthWest \
    -annotate +20+30 "Payment Information" \
    -annotate +20+70 "Card Number: 4532-0123-4567-8901" \
    -annotate +20+110 "Expiry: 12/25" \
    -annotate +20+150 "CVV: 123" \
    "${SCRIPT_DIR}/ocr_card.png"
echo "  생성됨: ocr_card.png (신용카드)"

# 3. 이메일이 포함된 이미지
convert -size 600x150 xc:white \
    -font "Helvetica" -pointsize 24 -fill black \
    -gravity NorthWest \
    -annotate +20+30 "Contact Information" \
    -annotate +20+70 "Email: test@example.com" \
    -annotate +20+110 "Manager: admin@company.co.kr" \
    "${SCRIPT_DIR}/ocr_email.png"
echo "  생성됨: ocr_email.png (이메일)"

# 4. 복합 정보가 포함된 이미지
convert -size 700x300 xc:white \
    -font "Helvetica" -pointsize 22 -fill black \
    -gravity NorthWest \
    -annotate +20+30 "Customer Registration Form" \
    -annotate +20+70 "Name: Kim Chulsoo" \
    -annotate +20+110 "RRN: 850215-1234561" \
    -annotate +20+150 "Phone: 010-9876-5432" \
    -annotate +20+190 "Email: chulsoo.kim@email.com" \
    -annotate +20+230 "Card: 5432-1234-5678-9012" \
    -annotate +20+270 "IP: 192.168.1.100" \
    "${SCRIPT_DIR}/ocr_mixed.png"
echo "  생성됨: ocr_mixed.png (복합 정보)"

# 5. 한글 텍스트 이미지 (한글 폰트 필요)
# 시스템에 한글 폰트가 있는 경우에만 생성
KOREAN_FONT=""
if [ -f "/System/Library/Fonts/AppleSDGothicNeo.ttc" ]; then
    KOREAN_FONT="/System/Library/Fonts/AppleSDGothicNeo.ttc"
elif [ -f "/usr/share/fonts/truetype/nanum/NanumGothic.ttf" ]; then
    KOREAN_FONT="/usr/share/fonts/truetype/nanum/NanumGothic.ttf"
fi

if [ -n "$KOREAN_FONT" ]; then
    convert -size 600x250 xc:white \
        -font "$KOREAN_FONT" -pointsize 22 -fill black \
        -gravity NorthWest \
        -annotate +20+30 "회원 가입 신청서" \
        -annotate +20+70 "성명: 박지성" \
        -annotate +20+110 "주민등록번호: 901230-1098767" \
        -annotate +20+150 "휴대전화: 010-5555-1234" \
        -annotate +20+190 "이메일: jisung.park@football.kr" \
        "${SCRIPT_DIR}/ocr_korean.png"
    echo "  생성됨: ocr_korean.png (한글 텍스트)"
else
    echo "  건너뜀: ocr_korean.png (한글 폰트 없음)"
fi

# 6. 개인정보 없는 이미지
convert -size 500x150 xc:white \
    -font "Helvetica" -pointsize 24 -fill black \
    -gravity NorthWest \
    -annotate +20+30 "Manty DLP System" \
    -annotate +20+70 "Version: 1.0.0" \
    -annotate +20+110 "No personal information" \
    "${SCRIPT_DIR}/ocr_no_pii.png"
echo "  생성됨: ocr_no_pii.png (개인정보 없음)"

echo ""
echo "이미지 생성 완료!"
echo "생성된 파일 목록:"
ls -la "${SCRIPT_DIR}"/ocr_*.png 2>/dev/null || echo "  (생성된 이미지 없음)"
