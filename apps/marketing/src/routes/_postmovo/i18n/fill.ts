/** Fills `{name}` placeholders in a text. */
export const fill = (text: string, values: Record<string, string | number>): string =>
	text.replace(/\{(\w+)\}/gu, (match, key: string) =>
		key in values ? String(values[key]) : match
	);

/** A named entry of a group of texts, or nothing when the group has no such name. */
export const named = <Text>(
	group: Readonly<Record<string, Text>>,
	name: string
): Text | undefined => Object.entries(group).find(([key]) => key === name)?.[1];
