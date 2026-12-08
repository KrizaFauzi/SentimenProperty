// Klien API backend Go. Semua permintaan lewat /api (di-proxy Vite saat dev, nginx saat produksi).

export type Health = { status: 'ok' | 'degraded'; checks: Record<string, string> };

export type JobStatus = {
	id: string;
	type: string;
	status: 'queued' | 'running' | 'done' | 'failed';
	progress: number;
	message: string;
	attempts: number;
	created_at: string;
	updated_at: string;
};

export class ApiError extends Error {
	constructor(
		public status: number,
		public code: string,
		message: string
	) {
		super(message);
		this.name = 'ApiError';
	}
}

async function request<T>(path: string, init?: RequestInit, okStatuses: number[] = []): Promise<T> {
	const res = await fetch(path, init);
	let body: unknown;
	try {
		body = await res.json();
	} catch {
		throw new ApiError(res.status, 'bad_response', `Respons tidak valid dari server (${res.status})`);
	}
	if (res.ok || okStatuses.includes(res.status)) return body as T;

	const err = (body as { error?: { code?: string; message?: string } })?.error;
	throw new ApiError(res.status, err?.code ?? 'unknown', err?.message ?? `HTTP ${res.status}`);
}

/** 503 tetap dikembalikan sebagai body: artinya ada dependensi yang tidak sehat. */
export const getHealth = () => request<Health>('/api/health', undefined, [503]);

export const enqueuePing = () => request<{ id: string }>('/api/jobs/ping', { method: 'POST' });

export const getJob = (id: string) => request<JobStatus>(`/api/jobs/${encodeURIComponent(id)}`);
