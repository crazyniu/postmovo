// PostMovo fork: the Insights report as Markdown, for notes and AI tools.
import type { ReportContent } from './report-pdf.ts';

function cell(value: string) {
	return value.replace(/\|/g, '\\|').replace(/\s+/g, ' ').trim() || '–';
}

function table(head: string[], rows: string[][]) {
	return [
		`| ${head.map(cell).join(' | ')} |`,
		`| ${head.map((_, index) => (index === 0 ? '---' : '---:')).join(' | ')} |`,
		...rows.map((row) => `| ${row.map(cell).join(' | ')} |`)
	].join('\n');
}

export function reportMarkdown(title: string, content: ReportContent): string {
	const { labels } = content;
	const parts = [`# ${title}`, content.subtitle];
	parts.push(
		`## ${labels.summary}`,
		content.compared,
		table(
			content.kpis.map((kpi) => kpi.label),
			[
				content.kpis.map((kpi) =>
					kpi.value ? `${kpi.value}${kpi.delta ? ` (${kpi.delta})` : ''}` : labels.notAvailable
				)
			]
		)
	);
	parts.push(`## ${labels.top}`);
	if (content.posts.length) {
		parts.push(
			content.posts
				.map(
					(post, index) =>
						`${index + 1}. ${cell(post.text)}\n   ${post.meta} · ${labels.views}: ${post.views || '–'} · ${labels.engagement}: ${post.engagement || '–'}`
				)
				.join('\n')
		);
	} else {
		parts.push(labels.noData);
	}
	if (content.table.rows.length) {
		parts.push(
			`## ${labels.performance}`,
			table(
				content.table.head,
				content.table.rows.map((row) => row.cells)
			)
		);
	}
	return `${parts.filter(Boolean).join('\n\n')}\n`;
}
