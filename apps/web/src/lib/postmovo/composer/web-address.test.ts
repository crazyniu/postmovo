import { expect, it } from 'vitest';
import { webAddress } from './web-address';

it.each([
	['example.com/book', 'https://example.com/book'],
	['  shop.example.com:8080/a?b=c ', 'https://shop.example.com:8080/a?b=c'],
	['https://example.com', 'https://example.com'],
	['http://example.com', 'http://example.com'],
	['tel:+1555', 'tel:+1555'],
	['just words', 'just words'],
	['word', 'word'],
	['', '']
])('completes %j to %j', (typed, address) => expect(webAddress(typed)).toBe(address));
