import { redirectChannel } from '#lib/route-aliases.ts';

export const prerender = false;

export const load = ({ params, url }: { params: { id: string }; url: URL }) =>
	redirectChannel(params.id, url);
