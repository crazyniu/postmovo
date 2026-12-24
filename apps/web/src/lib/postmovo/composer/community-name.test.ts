import { expect, it } from 'vitest';
import { communityName } from './community-name.ts';

it.each([
	['https://lemmy.example/c/makers', '!makers@lemmy.example'],
	['https://piefed.example/c/makers@lemmy.example', '!makers@lemmy.example'],
	['https://example.com/blog/post', ''],
	['37', '']
])('writes %s as "%s"', (address, name) => {
	expect(communityName(address)).toBe(name);
});
