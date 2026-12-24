import type { ThemeIconRole } from '@openpost/ui/themes/index';

/** Something that can be done with one row, in its "…" menu and in its drawer. */
export interface MoreAction {
	id: string;
	label: string;
	icon: ThemeIconRole;
	run: () => void;
	/** Takes something away: red, and last in the menu. */
	destructive?: boolean;
	/** Why it can't be used now; the row stays and says so. */
	reason?: string;
}
