import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import TruncatedText from './truncated-text.svelte';
import '../../routes/layout.css';

const longName = 'command-review-screenshot-final-final.png';

it('shows the full name on hover only when the line cuts it off', async () => {
	const cut = render(TruncatedText, { text: longName, class: 'w-24' });
	await userEvent.hover(cut.getByText(longName));
	await expect
		.poll(() => document.querySelector('[data-slot="tooltip-content"]')?.textContent?.trim())
		.toBe(longName);
	cut.unmount();

	vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
	try {
		const fits = render(TruncatedText, { text: 'logo.png', class: 'w-80' });
		await userEvent.hover(fits.getByText('logo.png'));
		// Advance past the open delay without a wall-clock wait.
		await vi.runOnlyPendingTimersAsync();
		expect(document.querySelector('[data-slot="tooltip-content"]')).toBeNull();
	} finally {
		vi.useRealTimers();
	}
});

it.each([
	['rtl', 'Literature and Correspondence Workshop', 'North'],
	['ltr', 'مقهى الشمال الكبير على شاطئ البحر', 'مقهى']
])(
	'on a page that runs %s a name that runs the other way keeps its beginning',
	(dir, long, short) => {
		const page = document.createElement('div');
		page.dir = dir;
		page.innerHTML = '<button class="block w-24 truncate"></button>'.repeat(2);
		document.body.append(page);
		const [cut, fits] = [...page.children].map((line, index) => {
			line.textContent = index ? short : long;
			const words = document.createRange();
			words.setStart(line.firstChild!, 0);
			words.setEnd(line.firstChild!, index ? short.length : 1);
			return { line: line.getBoundingClientRect(), words: words.getBoundingClientRect() };
		});
		page.remove();

		expect(cut.words.left).toBeGreaterThanOrEqual(cut.line.left - 1);
		expect(cut.words.right).toBeLessThanOrEqual(cut.line.right + 1);
		// A short one stays on the side the page is read from.
		const side = dir === 'rtl' ? 'right' : 'left';
		expect(Math.abs(fits.words[side] - fits.line[side])).toBeLessThan(2);
	}
);

it('keeps the name out of the tab order', async () => {
	const screen = await render(TruncatedText, { text: longName, class: 'w-24' });
	expect(screen.getByText(longName).element().hasAttribute('tabindex')).toBe(false);
});
