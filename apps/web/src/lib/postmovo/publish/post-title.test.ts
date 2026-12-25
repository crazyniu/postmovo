import { describe, expect, it } from 'vitest';
import { excerptText, postName, renditionTitle, sharedTitle, titleAbove } from './post-title.ts';

const channel = (platform: string, title: string, settings: Record<string, string> = {}) => ({
	platform,
	title,
	settings,
	body: '',
	segments: []
});
const post = (text: string, ...renditions: ReturnType<typeof channel>[]) => ({
	source_text: text,
	title: text.split('\n')[0],
	segments: [],
	renditions
});

describe('the title readers see', () => {
	it('is the one written for the channel, not the first line of the text', () => {
		const article = channel('wordpress', '## Why we built it', { title: 'A test article' });
		expect(renditionTitle(article)).toBe('A test article');
		expect(renditionTitle(channel('facebook', 'First line', { video_title: 'Level 20' }))).toBe(
			'Level 20'
		);
	});

	it('is the post title only where every post has one', () => {
		expect(renditionTitle(channel('youtube', ' Level 20 '))).toBe('Level 20');
		expect(renditionTitle(channel('lemmy', '## Why we **built** it'))).toBe('Why we built it');
		expect(renditionTitle(channel('mastodon', 'Our first line'))).toBe('');
	});

	it('heads a post only when its channels agree', () => {
		const wordpress = channel('wordpress', 'x', { title: 'One' });
		const devto = channel('devto', 'x', { title: 'One' });
		expect(sharedTitle(post('Text', wordpress, devto))).toBe('One');
		expect(sharedTitle(post('Text', wordpress, channel('mastodon', 'Text')))).toBe('');
		expect(sharedTitle(post('Text'))).toBe('');
	});
});

describe('a title above the text', () => {
	const long = 'How we finished level twenty of the new game without a single booster';

	it('is left out when the text begins with the same line', () => {
		expect(titleAbove('Level 20', 'Level 20\nAll done.')).toBe('');
		expect(titleAbove('Why we built it', '## Why we **built** it\nWe test.')).toBe('');
		expect(titleAbove(`${long.slice(0, 50)}…`, `${long}\nAll done.`)).toBe('');
	});

	it('stays when it says something of its own', () => {
		expect(titleAbove('Level', 'Level 20\nAll done.')).toBe('Level');
		expect(titleAbove('Level 20', 'All done.')).toBe('Level 20');
		expect(titleAbove('Level 20', '')).toBe('Level 20');
	});
});

describe('the words of a post in a list', () => {
	const text = '## Why we built it\nWe **test** [PostMovo](https://postmovo.com).';

	it('lose their Markdown marks where every channel renders them', () => {
		expect(excerptText(post(text, channel('wordpress', 'x'), channel('lemmy', 'x')))).toBe(
			'Why we built it\nWe test PostMovo.'
		);
	});

	it('stay as written where a channel shows the marks', () => {
		expect(excerptText(post(text, channel('wordpress', 'x'), channel('x', 'x')))).toBe(text);
		expect(excerptText(post(text))).toBe(text);
	});

	it('name a post without a title by its first line', () => {
		expect(postName(post(text))).toBe('Why we built it');
		expect(postName(post(text, channel('wordpress', 'x', { title: 'A test article' })))).toBe(
			'A test article'
		);
	});
});
