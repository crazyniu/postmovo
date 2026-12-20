import { expect, it } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import PostEditor from '@openpost/ui/components/post-editor';
import { formatText } from './unicode-format.ts';

it('formats the selected text and keeps it selected to toggle back', async () => {
	const changes: string[] = [];
	const screen = render(PostEditor, {
		id: 'format-editor',
		label: 'Post text',
		value: { body: 'Ship it\nnow' },
		onchange: (value) => changes.push(value.body)
	});
	const editor = screen.getByRole('textbox', { name: 'Post text' });
	await editor.click();
	await userEvent.keyboard('{ControlOrMeta>}a{/ControlOrMeta}');
	expect(screen.component.hasSelection()).toBe(true);

	screen.component.transformSelection((text) => formatText(text, 'bold'));
	await expect.poll(() => changes.at(-1)).toBe('𝗦𝗵𝗶𝗽 𝗶𝘁\n𝗻𝗼𝘄');

	screen.component.transformSelection((text) => formatText(text, 'bold'));
	await expect.poll(() => changes.at(-1)).toBe('Ship it\nnow');
});
