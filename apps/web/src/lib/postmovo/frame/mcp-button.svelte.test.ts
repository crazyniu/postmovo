import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { clearPage, renderPage } from '../kit/page.test-support.ts';
import McpButton from './mcp-button.svelte';
import '../../../routes/layout.css';

const answers = { '/feature-visibility': { mcp_url: 'https://mcp.example.test' } };

afterEach(clearPage);

it('copies one prompt that names this server and the guides', async () => {
	const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	renderPage(McpButton, answers);
	await page.getByTestId('top-bar-mcp').click();
	await expect
		.element(page.getByTestId('setup-prompt'))
		.toHaveTextContent('https://mcp.example.test');
	await page.getByTestId('setup-prompt-copy').click();
	await expect.poll(() => copy.mock.calls.length).toBe(1);
	expect(copy.mock.calls[0][0]).toContain('https://mcp.example.test');
	expect(copy.mock.calls[0][0]).toContain('https://postmovo.com/agents.md');
});

it('is left out for people who only approve', async () => {
	renderPage(McpButton, answers, { review_only_access: true });
	await expect.element(page.getByTestId('top-bar-mcp')).not.toBeInTheDocument();
});
