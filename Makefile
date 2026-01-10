.PHONY: build build-ocr run test clean

# Default build without OCR
build:
	go build -o manty-dlp .

# Build with OCR support (requires Tesseract installed)
build-ocr:
	CGO_CXXFLAGS="-I/opt/homebrew/Cellar/leptonica/1.87.0/include -I/opt/homebrew/Cellar/tesseract/5.5.2/include" \
	CGO_CFLAGS="-I/opt/homebrew/Cellar/leptonica/1.87.0/include -I/opt/homebrew/Cellar/tesseract/5.5.2/include" \
	CGO_LDFLAGS="-L/opt/homebrew/Cellar/leptonica/1.87.0/lib -L/opt/homebrew/Cellar/tesseract/5.5.2/lib -ltesseract -lleptonica" \
	go build -tags ocr -o manty-dlp .

# Run the server
run: build
	./manty-dlp

# Run with OCR
run-ocr: build-ocr
	./manty-dlp

# Run tests
test:
	go test ./... -v

# Clean build artifacts
clean:
	rm -f manty-dlp
