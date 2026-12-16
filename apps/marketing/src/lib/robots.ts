export const publicContentSignal = 'Content-Signal: search=yes, ai-input=yes, ai-train=yes';

export function renderPublicRobots() {
	return [
		'# OpenPost permits search, AI input, and model training for public pages.',
		'User-agent: *',
		publicContentSignal,
		'Allow: /',
		'',
		'Sitemap: https://postmovo.com/sitemap.xml',
		'Sitemap: https://postmovo.com/docs/sitemap.xml',
		'# Agent Markdown indexes: https://postmovo.com/sitemap.md and https://postmovo.com/docs/sitemap.md',
		''
	].join('\n');
}
