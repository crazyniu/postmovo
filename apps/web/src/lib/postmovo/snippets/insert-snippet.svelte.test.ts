import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import PostEditor from '@openpost/ui/components/post-editor';

it('inserts every line of a multi-line snippet', async () => {
	const changes: string[] = [];
	const screen = render(PostEditor, {
		id: 'snippet-editor',
		label: 'Post text',
		value: { body: '' },
		onchange: (value) => changes.push(value.body)
	});
	await expect.element(screen.getByRole('textbox', { name: 'Post text' })).toBeInTheDocument();

	screen.component.insertText('#gamedev\n— Play free at example.com');

	await expect.poll(() => changes.at(-1)).toBe('#gamedev\n— Play free at example.com');
});
