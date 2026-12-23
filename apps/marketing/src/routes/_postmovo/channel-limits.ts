// What one post may carry on each channel, and whether PostMovo can delete it there. The numbers
// are the defaults PostMovo checks a post against: text from `@openpost/platform-text`, media
// from the capability catalogue behind the docs' media limits guide, deletion from the server's
// `postDeleteScopes`. `channel-limits.test.ts` holds this table against all three.
export interface ChannelLimits {
	/** The longest text, in characters. */
	text: number;
	/** The most images in one post; missing where a post takes none. */
	images?: number;
	/** Missing where a post takes no video; empty where the network names no fixed limit. */
	video?: { minutes?: number; megabytes?: number };
	/** PostMovo can delete a sent post from the network. */
	deletes?: boolean;
}

const limits = {
	facebook: {
		text: 63206,
		images: 10,
		video: { minutes: 720, megabytes: 2048 },
		deletes: true
	},
	instagram: { text: 2200, images: 20, video: { minutes: 3, megabytes: 2048 }, deletes: true },
	threads: { text: 500, images: 20, video: { minutes: 3, megabytes: 2048 } },
	linkedin: { text: 3000, images: 20, video: { minutes: 30, megabytes: 500 } },
	bluesky: { text: 300, images: 10, video: { minutes: 10, megabytes: 300 }, deletes: true },
	x: { text: 280, images: 4, video: { minutes: 20, megabytes: 8192 } },
	tiktok: { text: 2200, images: 35, video: { minutes: 10, megabytes: 4096 } },
	youtube: { text: 5000, video: { minutes: 720, megabytes: 2048 }, deletes: true },
	googlebusiness: { text: 1500, images: 1 },
	pinterest: { text: 800, images: 5, video: { minutes: 15, megabytes: 2048 } },
	mastodon: { text: 500, images: 4, video: { megabytes: 99 }, deletes: true },
	discord: { text: 2000, images: 10, video: { megabytes: 10 } },
	telegram: { text: 4096, images: 10, video: {}, deletes: true },
	tumblr: { text: 50000, images: 30, video: {}, deletes: true },
	wordpress: { text: 100000, images: 10, deletes: true },
	devto: { text: 100000 },
	hashnode: { text: 90000 },
	nostr: { text: 15000, images: 4, deletes: true },
	twitch: { text: 500, deletes: true },
	kick: { text: 500, deletes: true },
	dribbble: { text: 10000, images: 1, deletes: true },
	whop: { text: 20000, images: 10 },
	listmonk: { text: 100000 },
	pixelfed: { text: 500, images: 4, deletes: true },
	peertube: { text: 5000, video: {} },
	lemmy: { text: 50000, images: 1 },
	piefed: { text: 50000, images: 1 }
} satisfies Record<string, ChannelLimits>;

/** Each channel's limits by its slug. */
export const channelLimits: ReadonlyMap<string, ChannelLimits> = new Map(Object.entries(limits));

/** A video limit in a language's own units: "10 min, 300 MB"; empty when nothing is fixed. */
export function videoLimit(video: NonNullable<ChannelLimits['video']>, lang: string): string {
	const measure = (value: number, unit: string) =>
		new Intl.NumberFormat(lang, { style: 'unit', unit, unitDisplay: 'short' }).format(value);
	const { minutes, megabytes } = video;
	const length =
		minutes === undefined
			? undefined
			: minutes >= 60
				? measure(minutes / 60, 'hour')
				: measure(minutes, 'minute');
	const size =
		megabytes === undefined
			? undefined
			: megabytes >= 1024
				? measure(megabytes / 1024, 'gigabyte')
				: measure(megabytes, 'megabyte');
	return [length, size].filter(Boolean).join(' · ');
}
