// Which of the look's five chart colours each line of a chart gets.
import { getPlatformKey } from '#lib/utils.ts';

const slots = [1, 2, 3, 4, 5] as const;
type Slot = (typeof slots)[number];

/**
 * Every line keeps the colour it has a claim to, so filtering does not repaint
 * the ones that stay; the others take what is left. At most five lines.
 */
export function seriesColors(
	ids: readonly string[],
	claim: (id: string) => Slot | undefined
): ReadonlyMap<string, string> {
	const given = new Map<string, Slot>();
	const free = new Set<Slot>(slots);
	for (const id of ids) {
		const slot = claim(id);
		if (slot && free.delete(slot)) given.set(id, slot);
	}
	const left = [...free];
	return new Map(ids.map((id) => [id, `var(--chart-${given.get(id) ?? left.shift() ?? 1})`]));
}

const networkSlots = new Map<string, Slot>([
	['tiktok', 1],
	['youtube', 2],
	['facebook', 3],
	['instagram', 4],
	['linkedin', 5],
	['x', 3],
	['threads', 2],
	['pinterest', 5],
	['bluesky', 1]
]);
export const networkSlot = (platform: string) => networkSlots.get(getPlatformKey(platform));
export const slotAt = (index: number): Slot | undefined => slots[index];
