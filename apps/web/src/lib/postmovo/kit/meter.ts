export type MeterTone = 'ok' | 'near' | 'full';

/** How much of a limit is used, as a whole percentage from 0 to 100. */
export function meterPercent(used: number, limit: number): number {
	if (limit <= 0) return 0;
	return Math.min(100, Math.max(0, Math.round((used / limit) * 100)));
}

/** Near from 80%; full when nothing is left. */
export function meterTone(used: number, limit: number): MeterTone {
	if (limit > 0 && used >= limit) return 'full';
	return meterPercent(used, limit) >= 80 ? 'near' : 'ok';
}
