/** What an author typed as an address, with the "https://" they left out. */
export function webAddress(typed: string): string {
	const value = typed.trim();
	if (!value || /^[a-z][a-z\d+.-]*:/i.test(value.replace(/^[^/:]+:\d+/, ''))) return value;
	const address = `https://${value}`;
	return /^[^\s/]+\.[^\s/.]{2,}/.test(value) && URL.canParse(address) ? address : value;
}
