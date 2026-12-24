/** One choice of a menu in a page's toolbar. */
export interface PickOption<Value extends string = string> {
	value: Value;
	label: string;
	/** How many rows it leaves. */
	count?: number;
	/** Shows this network's mark before the label. */
	platform?: string;
	/** Shows a dot of this colour before the label. */
	color?: string;
	disabled?: boolean;
}

/** One group of a page's filter menu: several choices at once, or one. */
export interface FilterGroup {
	id: string;
	label: string;
	options: readonly PickOption[];
	/** The choices that are on; none means the group filters nothing. */
	chosen: readonly string[];
	/** Only one choice at a time. */
	single?: boolean;
	onchange: (chosen: string[]) => void;
}
