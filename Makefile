# BVM Library Makefile
# Fokus pada pengujian dan validasi library

.PHONY: test test-game clean help

all: test

# Menjalankan semua test di seluruh sub-folder
test:
	@echo "🧪 Menjalankan seluruh pengujian library..."
	go test ./...
	@echo "✅ Semua modul tervalidasi."

# Menjalankan test spesifik modul Game
test-game:
	@echo "🎮 Menguji Engine Game..."
	go test -v ./game/...

# Pembersihan cache
clean:
	@echo "🧹 Membersihkan cache go..."
	go clean -testcache
	@echo "✨ Bersih!"

help:
	@echo "Perintah Library:"
	@echo "  make test      - Menjalankan seluruh unit test"
	@echo "  make test-game - Menguji logika inventory & game"
