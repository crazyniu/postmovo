/** Fills `{name}` placeholders in a text. */
export const fill = (text: string, values: Record<string, string | number>): string =>
	text.replace(/\{(\w+)\}/gu, (match, key: string) =>
		key in values ? String(values[key]) : match
	);
