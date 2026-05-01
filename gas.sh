#!/bin/bash

# Target Operasi: BVM Foundation Library
cd ~/bvm-lib

echo "📚 Memulai sinkronisasi BVM Library ke Awan..."

# 1. Menambahkan semua perubahan
git add .

# 2. Perhitungan Versi
latest_tag=$(git tag --list 'v*' | sort -V | tail -n 1)
if [ -z "$latest_tag" ]; then
    next_tag="v1.0.0"
else
    base_version=$(echo $latest_tag | cut -d. -f1,2)
    patch_version=$(echo $latest_tag | cut -d. -f3)
    next_tag="$base_version.$((patch_version + 1))"
fi

echo "📟 Versi Library terakhir : $latest_tag"
echo "🆕 Menyiapkan versi baru    : $next_tag"

# 3. Pesan Komando
echo "📝 Apa pesan untuk versi $next_tag ini, Jenderal?"
read message

if [ -z "$message" ]; then
    message="Release stable foundation library"
fi

# 4. Eksekusi Git
git commit -m "$next_tag: $message"
git tag -a "$next_tag" -m "$message"

echo "📡 Mengirim armada Library ke GitHub..."
git push origin HEAD
git push origin "$next_tag"

echo "---------------------------------------"
echo "✅ MISI LIBRARY SELESAI!"
echo "📍 Versi  : $next_tag"
echo "🚀 Status : Foundation Library aman di Awan."
