# 📚 BVM Library (Standard Core)

BVM Library adalah kumpulan modul standar yang digunakan di seluruh ekosistem **BVM (Bitcoin Virtual Machine)**. Library ini menyediakan abstraksi untuk tipe data inti, kriptografi, dan kontrak pintar (Wasm SDK).

## 🏗️ Struktur Modul
* **core-types**: Definisi standar Blok dan Transaksi.
* **crypto**: Implementasi dompet dan tanda tangan digital.
* **sdk**: Interface standar untuk pengembangan Smart Contract (BVM Standard).
* **game**: Engine dasar untuk logika inventory dan state game on-chain.
* **logger & nonce**: Alat pendukung untuk pencatatan dan manajemen urutan transaksi.

## 🚀 Integrasi
Untuk menggunakan library ini dalam proyek Go Anda:
\`\`\`go
import "github.com/aziskebanaran/bvm-lib/crypto"
\`\`\`

## 🛠️ Pengujian
Pastikan semua logika berjalan dengan benar sebelum melakukan push:
\`\`\`bash
make test
\`\`\`

---
**Status**: Core Foundation Ready | Standardized 🫡
