import { describe, expect, it } from 'vitest';
import { classify, findByName, formatNumber, pct, score, wrapIndex } from './sentiment';

describe('score & classify', () => {
	it('skor = (positif − negatif) / total', () => {
		expect(score({ pos: 108, neu: 55, neg: 41 })).toBeCloseTo(0.328, 3);
		expect(score({ pos: 0, neu: 0, neg: 0 })).toBe(0);
	});

	it('memberi label sesuai ambang ±0,10', () => {
		expect(classify({ pos: 108, neu: 55, neg: 41 })).toBe('pos');
		expect(classify({ pos: 40, neu: 20, neg: 40 })).toBe('neu');
		expect(classify({ pos: 20, neu: 40, neg: 40 })).toBe('neg');
	});

	it('skor tepat 0,10 masih netral', () => {
		expect(classify({ pos: 30, neu: 60, neg: 20 })).toBe('neu');
		expect(classify({ pos: 20, neu: 60, neg: 30 })).toBe('neu');
	});

	it('kurang dari 30 teks = data kurang', () => {
		expect(classify({ pos: 25, neu: 2, neg: 2 })).toBe('nodata');
		expect(classify({ pos: 26, neu: 2, neg: 2 })).toBe('pos');
	});
});

describe('format', () => {
	it('memakai format angka Indonesia', () => {
		expect(formatNumber(3000)).toBe('3.000');
		expect(formatNumber(1850)).toBe('1.850');
	});

	it('menghitung persen bulat', () => {
		expect(pct(108, 204)).toBe('53%');
		expect(pct(0, 0)).toBe('0%');
	});
});

describe('wrapIndex', () => {
	it('melingkar di kedua ujung', () => {
		expect(wrapIndex(-1, 4)).toBe(3);
		expect(wrapIndex(4, 4)).toBe(0);
		expect(wrapIndex(2, 4)).toBe(2);
	});
});

describe('findByName', () => {
	const items = [{ name: 'Jakarta Selatan' }, { name: 'Surabaya' }];
	it('tidak peka huruf besar/kecil dan spasi', () => {
		expect(findByName(items, ' surabaya ')).toBe(1);
	});
	it('-1 jika tidak ada', () => {
		expect(findByName(items, 'Malang')).toBe(-1);
	});
});
