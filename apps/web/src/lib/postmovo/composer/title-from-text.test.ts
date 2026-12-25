import { expect, it } from 'vitest';
import { titleFromText, youtubeTitle } from './title-from-text.ts';

// The server decides the real title; its copy of these cases is
// apps/server/internal/providerlimits/youtube_test.go.
it.each([
	['first line with words', '\n  Opening day \nCome by', 'Opening day'],
	['refused characters', 'We <3 apples > pears', 'We 3 apples pears'],
	['line of refused ones only', '<>\nOpening day', 'Opening day'],
	['cut between words', 'orchard '.repeat(20), 'orchard '.repeat(12).trim()],
	['cut after a comma', 'orchard, '.repeat(20), `${'orchard, '.repeat(10)}orchard`],
	['exactly the limit', `${'a'.repeat(100)} b`, 'a'.repeat(100)],
	['no space to cut at', '果'.repeat(120), '果'.repeat(100)],
	['no text', ' \n ', '']
])('%s', (_name, text, title) => {
	expect(youtubeTitle(text)).toBe(title);
});

it('keeps those characters for other networks', () => {
	expect(titleFromText('We <3 apples')).toBe('We <3 apples');
});
