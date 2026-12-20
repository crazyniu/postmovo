// PostMovo fork: Buffer's channel filter on Publish. One channel is that
// channel's page (`channel`); any other choice is the `channels` list, with
// `none` for no channel. No parameter shows every channel.

/** The channels shown; null shows every channel. */
export type ChannelSelection = readonly string[] | null;

export function channelSelection(url: {
	searchParams: Pick<URLSearchParams, 'get'>;
}): ChannelSelection {
	const single = url.searchParams.get('channel');
	if (single) return [single];
	const list = url.searchParams.get('channels');
	if (list === null) return null;
	return list === 'none' ? [] : list.split(',').filter(Boolean);
}

/** The URL parameters for a choice of channels out of all of them. */
export type ChannelSelectionParams = { channel: string; channels: string };

export function channelSelectionParams(
	chosen: readonly string[],
	all: readonly string[]
): ChannelSelectionParams {
	const kept = all.filter((id) => chosen.includes(id));
	if (kept.length === all.length) return { channel: '', channels: '' };
	if (kept.length === 1) return { channel: kept[0]!, channels: '' };
	return { channel: '', channels: kept.length ? kept.join(',') : 'none' };
}
