import type { BadgeVariant } from '@openpost/ui/components/badge';
import type { ThemeIconRole } from '@openpost/ui/themes/index';

/** One number of a row of numbers. */
export interface Stat {
	id: string;
	label: string;
	icon?: ThemeIconRole;
	value: string;
	/** How it moved, such as "+12%". */
	change?: { text: string; tone: BadgeVariant; title?: string };
	/** What the change or the value is about, in a small box. */
	note?: string;
	/** Stands before the value, for a number of one post. */
	platform?: string;
	onopen?: () => void;
	/** Not one to choose, in a row that chooses what a chart draws. */
	fixed?: boolean;
}
