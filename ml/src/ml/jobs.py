"""Handler job yang dijalankan worker. Tambahkan jenis job baru ke HANDLERS."""

from collections.abc import Callable
from dataclasses import dataclass

from ml.config import Settings
from ml.storage import Storage


@dataclass
class JobContext:
    job_id: str
    storage: Storage
    settings: Settings
    progress: Callable[[int, str], None]


def ping(ctx: JobContext, payload: dict) -> None:
    """Job uji: melaporkan progres dan menulis objek kecil ke storage."""
    ctx.progress(25, "mulai")
    ctx.progress(50, "menulis ke storage")
    ctx.storage.put_object(ctx.settings.s3_bucket_models, f"ping/{ctx.job_id}.txt", b"pong")
    ctx.progress(75, "hampir selesai")


HANDLERS: dict[str, Callable[[JobContext, dict], None]] = {"ping": ping}
