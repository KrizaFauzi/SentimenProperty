#!/bin/sh
# Tulis konfigurasi identitas S3 dari env, lalu jalankan SeaweedFS (master+volume+filer+s3).
set -eu

: "${S3_ACCESS_KEY:?S3_ACCESS_KEY wajib diisi}"
: "${S3_SECRET_KEY:?S3_SECRET_KEY wajib diisi}"

mkdir -p /etc/seaweedfs
cat > /etc/seaweedfs/s3.json <<JSON
{
  "identities": [
    {
      "name": "app",
      "credentials": [
        { "accessKey": "${S3_ACCESS_KEY}", "secretKey": "${S3_SECRET_KEY}" }
      ],
      "actions": ["Admin", "Read", "Write", "List", "Tagging"]
    }
  ]
}
JSON

exec weed server -dir=/data -s3 -s3.port=8333 -s3.config=/etc/seaweedfs/s3.json
