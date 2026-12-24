import type { BadgeTone } from '@openpost/ui/components/badge';

/** One number of a row of numbers. */
export interface Stat {
	id: string;
	label: string;
	value: string;
	/** How it moved, such as "+12%". */
	change?: { text: string; tone: BadgeTone; title?: string };
	/** What the change or the value is about, in a small box. */
	note?: string;
	/** Stands before the value, for a number of one post. */
	platform?: string;
	onopen?: () => void;
}
