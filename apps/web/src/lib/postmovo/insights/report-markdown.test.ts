import { describe, expect, it } from 'vitest';
import { reportMarkdown } from './report-markdown.ts';
import type { ReportContent } from './report-pdf.ts';

const content: ReportContent = {
	subtitle: 'Nov 19 – Dec 18, 2026 · All channels',
	compared: 'Compared to Oct 20 – Nov 18',
	labels: {
		summary: 'Summary',
		top: 'Top posts',
		performance: 'Performance by channel',
		views: 'Views',
		engagement: 'Engagement',
		notAvailable: 'Not available',
		noData: 'No posts yet',
		page: (page, total) => `${page} / ${total}`
	},
	kpis: [
		{ label: 'Posts', value: '242' },
		{ label: 'Followers', value: '1.2K', delta: '+25' },
		{ label: 'Reach', value: '' }
	],
	series: [],
	posts: [
		{ meta: '@littlejoy · Dec 3', text: 'Level 20 | Level 150', views: '33K', engagement: '141' }
	],
	table: { head: ['Channel', 'Posts'], rows: [{ cells: ['@littlejoy', '12'] }] }
};

describe('reportMarkdown', () => {
	it('prints the summary, top posts and channel table', () => {
		const markdown = reportMarkdown('Littlejoy · Insights', content);
		expect(markdown).toContain('# Littlejoy · Insights');
		expect(markdown).toContain('| Posts | Followers | Reach |');
		expect(markdown).toContain('| 242 | 1.2K (+25) | Not available |');
		expect(markdown).toContain('1. Level 20 \\| Level 150');
		expect(markdown).toContain('## Performance by channel');
		expect(markdown).toContain('| @littlejoy | 12 |');
	});

	it('leaves out the channel table when there is none', () => {
		const markdown = reportMarkdown('Report', {
			...content,
			posts: [],
			table: { head: [], rows: [] }
		});
		expect(markdown).toContain('No posts yet');
		expect(markdown).not.toContain('## Performance by channel');
	});
});
