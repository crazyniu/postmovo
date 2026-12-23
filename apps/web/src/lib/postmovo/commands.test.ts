import { afterEach, describe, expect, it } from 'vitest';
import { queryClient } from '#lib/query/client.ts';
import { postmovoCommands } from './commands.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

const item = (id: string) => ({ id, label: id, run: () => {} });
const groups = [{ id: 'nav', heading: 'Go to', items: [item('nav:posts'), item('nav:links')] }];
const shownIDs = () => postmovoCommands(groups).flatMap((group) => group.items.map(({ id }) => id));

afterEach(() => queryClient.clear());

describe('postmovoCommands', () => {
	it('drops the link commands where links cannot be served', () => {
		queryClient.setQueryData(featureVisibilityQueryOptions().queryKey, { hidden: ['links'] });
		expect(shownIDs()).toEqual(['nav:posts']);
	});

	it('keeps every command otherwise', () => {
		expect(shownIDs()).toEqual(['nav:posts', 'nav:links']);
	});
});
