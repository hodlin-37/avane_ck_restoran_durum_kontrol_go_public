#!/bin/bash

# Hata olursa scripti durdur
set -e

# X ekran ortamını ayarla (grafik oturumlar için zorunlu)
export DISPLAY=:0

# Çalışma dizinine git
cd /home/avane/Masaüstü/restoran_durum_kontrol-main || exit 1

# Log dosyasını tarihli oluştur
LOGFILE="logs/log_$(date +%F).log"

# Uygulamayı çalıştır
./restoran_durum_kontrol >> "$LOGFILE" 2>&1
