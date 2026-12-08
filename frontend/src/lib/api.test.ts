import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, enqueuePing, getHealth, getJob } from './api';

function mockFetch(status: number, body: string, contentType = 'application/json') {
	vi.stubGlobal(
		'fetch',
		vi.fn(async () => new Response(body, { status, headers: { 'Content-Type': contentType } }))
	);
}

afterEach(() => vi.unstubAllGlobals());

describe('getHealth', () => {
	it('mengembalikan body degraded pada 503 (bukan error)', async () => {
		mockFetch(503, JSON.stringify({ status: 'degraded', checks: { redis: 'unavailable' } }));
		await expect(getHealth()).resolves.toEqual({
			status: 'degraded',
			checks: { redis: 'unavailable' }
		});
	});
});

describe('getJob', () => {
	it('melempar ApiError dengan code dari error envelope', async () => {
		mockFetch(404, JSON.stringify({ error: { code: 'job_not_found', message: 'tidak ada' } }));
		const err = await getJob('x').catch((e) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(404);
		expect(err.code).toBe('job_not_found');
	});

	it('mengembalikan status job pada 200', async () => {
		mockFetch(200, JSON.stringify({ id: 'x', status: 'done', progress: 100 }));
		await expect(getJob('x')).resolves.toMatchObject({ id: 'x', status: 'done', progress: 100 });
	});
});

describe('enqueuePing', () => {
	it('melempar ApiError bad_response untuk body non-JSON', async () => {
		mockFetch(502, '<html>Bad Gateway</html>', 'text/html');
		const err = await enqueuePing().catch((e) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(502);
		expect(err.code).toBe('bad_response');
	});

	it('mengirim POST dan mengembalikan id', async () => {
		mockFetch(202, JSON.stringify({ id: 'abc' }));
		await expect(enqueuePing()).resolves.toEqual({ id: 'abc' });
		expect(fetch).toHaveBeenCalledWith('/api/jobs/ping', expect.objectContaining({ method: 'POST' }));
	});
});
