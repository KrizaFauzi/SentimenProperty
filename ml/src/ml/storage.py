"""Akses object storage (SeaweedFS) lewat API S3."""

from typing import Protocol

import boto3
from botocore.config import Config

from ml.config import Settings


class Storage(Protocol):
    def put_object(self, bucket: str, key: str, body: bytes) -> None: ...


class S3Storage:
    def __init__(self, settings: Settings) -> None:
        self._client = boto3.client(
            "s3",
            endpoint_url=settings.s3_endpoint,
            region_name=settings.s3_region,
            aws_access_key_id=settings.s3_access_key,
            aws_secret_access_key=settings.s3_secret_key,
            config=Config(s3={"addressing_style": "path"}),
        )

    def put_object(self, bucket: str, key: str, body: bytes) -> None:
        self._client.put_object(Bucket=bucket, Key=key, Body=body)
