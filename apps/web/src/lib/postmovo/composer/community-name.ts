/** PostMovo fork: how a community is written, `!name@host`, from its address. Empty for anything else. */
export function communityName(address: string): string {
	const match = /^https:\/\/([^/]+)\/[cm]\/([^/@]+)(?:@([^/]+))?$/u.exec(address);
	return match ? `!${match[2]}@${match[3] ?? match[1]}` : '';
}
