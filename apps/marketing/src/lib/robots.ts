export const publicContentSignal = 'Content-Signal: search=yes, ai-input=yes, ai-train=yes';

export function renderPublicRobots() {
	return [
		'# PostMovo permits search, AI input, and model training for public pages.',
		'User-agent: *',
		publicContentSignal,
		'Allow: /',
		'',
		'Sitemap: https://postmovo.com/sitemap.xml',
		'Sitemap: https://postmovo.com/docs/sitemap.xml',
		''
	].join('\n');
}
