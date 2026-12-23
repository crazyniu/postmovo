// Articles are written for all of PostMovo's networks. Until a network has opened, or while its posts
// still arrive as drafts, an article that uses it carries `{{status:instagram}}` (or several,
// `{{status:instagram,threads}}`) as a paragraph of its own, just before its sign-up link. The build
// writes the line that is true that day, and nothing once every network named is fully open.
import { postmovoChannels, type PostmovoChannel } from '@openpost/social-images/postmovo-site';

type Channel = Pick<PostmovoChannel, 'slug' | 'name' | 'live' | 'draft'>;

const token = /\{\{status:([a-z,\s]+)\}\}/gu;

const listed = (items: readonly string[]) =>
	items.length < 2 ? items.join('') : `${items.slice(0, -1).join(', ')} and ${items.at(-1)}`;
const linked = (channels: readonly Channel[]) =>
	listed(channels.map(({ slug, name }) => `[${name}](/channels/${slug})`));

function sentence(channels: readonly Channel[], open: number) {
	const closed = channels.filter((channel) => !channel.live);
	const drafts = channels.filter((channel) => channel.live && channel.draft);
	return [
		...(closed.length > 0
			? [
					`Opening next in PostMovo: ${linked(closed)}. [${open} other networks](/channels) are open today.`
				]
			: []),
		...drafts.map(
			(channel) =>
				`For now, a post for ${linked([channel])} arrives in your ${channel.name} inbox at the planned time, and you tap **Post** there.`
		)
	].join(' ');
}

export const channelStatus = (
	markdown: string,
	source: string,
	channels: readonly Channel[] = postmovoChannels
) =>
	markdown.replace(token, (_match, slugs: string) =>
		sentence(
			slugs.split(',').map((slug) => {
				const channel = channels.find((item) => item.slug === slug.trim());
				if (!channel) throw new Error(`${source}: no channel is called "${slug.trim()}"`);
				return channel;
			}),
			channels.filter((channel) => channel.live).length
		)
	);
