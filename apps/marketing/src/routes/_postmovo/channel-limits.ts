// What one post may carry on each channel, and whether PostMovo can delete it there. The numbers
// are the defaults PostMovo checks a post against: text from `@openpost/platform-text`, media
// from the capability catalogue behind the docs' media limits guide, deletion from the server's
// `postDeleteScopes`. `channel-limits.test.ts` holds this table against all three.
export interface ChannelLimits {
	/** The longest text, in characters. */
	text: number;
	/** The most images in one post; missing where a post takes none. */
	images?: { most: number; files: string };
	/** Missing where a post takes no video; only files where the network names no fixed limit. */
	video?: { minutes?: number; megabytes?: number; files: string };
	/** PostMovo can delete a sent post from the network. */
	deletes?: boolean;
}

const limits = {
	facebook: {
		text: 63206,
		images: { most: 10, files: 'JPEG, PNG, WebP' },
		video: { minutes: 720, megabytes: 2048, files: 'MP4, MOV' },
		deletes: true
	},
	instagram: {
		text: 2200,
		images: { most: 20, files: 'JPEG, PNG, WebP' },
		video: { minutes: 3, megabytes: 2048, files: 'MP4, MOV' },
		deletes: true
	},
	threads: {
		text: 500,
		images: { most: 20, files: 'JPEG, PNG, WebP' },
		video: { minutes: 3, megabytes: 2048, files: 'MP4, MOV' }
	},
	linkedin: {
		text: 3000,
		images: { most: 20, files: 'JPEG, PNG, GIF' },
		video: { minutes: 30, megabytes: 500, files: 'MP4' }
	},
	bluesky: {
		text: 300,
		images: { most: 10, files: 'JPEG, PNG, WebP, GIF' },
		video: { minutes: 10, megabytes: 300, files: 'MP4' },
		deletes: true
	},
	x: {
		text: 280,
		images: { most: 4, files: 'JPEG, PNG, WebP, GIF' },
		video: { minutes: 20, megabytes: 8192, files: 'MP4, MOV' }
	},
	tiktok: {
		text: 2200,
		images: { most: 35, files: 'JPEG, WebP' },
		video: { minutes: 10, megabytes: 4096, files: 'MP4, MOV, WebM' }
	},
	youtube: {
		text: 5000,
		video: { minutes: 720, megabytes: 2048, files: 'MP4, MOV' },
		deletes: true
	},
	googlebusiness: { text: 1500, images: { most: 1, files: 'JPEG, PNG' } },
	pinterest: {
		text: 800,
		images: { most: 5, files: 'JPEG, PNG, WebP' },
		video: { minutes: 15, megabytes: 2048, files: 'MP4' }
	},
	mastodon: {
		text: 500,
		images: { most: 4, files: 'JPEG, PNG, WebP, GIF' },
		video: { megabytes: 99, files: 'MP4, MOV, WebM' },
		deletes: true
	},
	discord: {
		text: 2000,
		images: { most: 10, files: 'JPEG, PNG, WebP, GIF' },
		video: { megabytes: 10, files: 'MP4, MOV, WebM' }
	},
	telegram: {
		text: 4096,
		images: { most: 10, files: 'JPEG, PNG, WebP, GIF' },
		video: { files: 'MP4, MOV' },
		deletes: true
	},
	slack: { text: 12000, images: { most: 10, files: 'JPEG, PNG, GIF' }, deletes: true },
	tumblr: {
		text: 50000,
		images: { most: 30, files: 'JPEG, PNG, WebP, GIF' },
		video: { files: 'MP4' },
		deletes: true
	},
	wordpress: { text: 100000, images: { most: 10, files: 'JPEG, PNG, WebP, GIF' }, deletes: true },
	devto: { text: 100000 },
	hashnode: { text: 90000 },
	nostr: { text: 15000, images: { most: 4, files: 'JPEG, PNG, WebP, GIF' }, deletes: true },
	twitch: { text: 500, deletes: true },
	kick: { text: 500, deletes: true },
	dribbble: { text: 10000, images: { most: 1, files: 'JPEG, PNG, GIF' }, deletes: true },
	whop: { text: 20000, images: { most: 10, files: 'JPEG, PNG, WebP, GIF' } },
	listmonk: { text: 100000 },
	pixelfed: { text: 500, images: { most: 4, files: 'JPEG, PNG, WebP, GIF' }, deletes: true },
	peertube: { text: 5000, video: { files: 'MP4, MOV, WebM, MKV' } },
	lemmy: { text: 50000, images: { most: 1, files: 'JPEG, PNG, WebP, GIF' } },
	piefed: { text: 50000, images: { most: 1, files: 'JPEG, PNG, WebP, GIF' } }
} satisfies Record<string, ChannelLimits>;

/** Each channel's limits by its slug. */
export const channelLimits: ReadonlyMap<string, ChannelLimits> = new Map(Object.entries(limits));

/** A video limit in a language's own units: "10 min, 300 MB"; empty when nothing is fixed. */
export function videoLimit(
	video: Omit<NonNullable<ChannelLimits['video']>, 'files'>,
	lang: string
): string {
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
