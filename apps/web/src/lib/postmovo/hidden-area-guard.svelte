<script lang="ts">
	// PostMovo fork: pages of areas hidden from the signed-in user send them
	// to Publish, and upstream's Scratchpad, Inbox and Analytics send a customer
	// to Create, Community and Insights. The server refuses hidden areas'
	// requests either way.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { createQuery } from '@tanstack/svelte-query';
	import { feedbackConfigQueryOptions } from '@openpost/query-catalog';
	import { feedbackQueryAPI } from '#lib/query/feedback.ts';
	import {
		featureVisibilityQueryOptions,
		isHiddenAreaRoute,
		isRemovedRoute,
		replacedRoutePath
	} from './shell.ts';

	const visibility = createQuery(() => featureVisibilityQueryOptions());
	// Read once for the shell: the command palette offers feedback only where
	// the server can deliver it.
	createQuery(() => feedbackConfigQueryOptions(feedbackQueryAPI));

	// The last answer is kept in the browser, so a hidden page bounces before
	// the server has answered again.
	const storageKey = 'postmovo.hidden-areas';
	function remembered(): string[] {
		try {
			const value: unknown = JSON.parse(localStorage.getItem(storageKey) ?? '[]');
			return Array.isArray(value) ? value.map(String) : [];
		} catch {
			return [];
		}
	}
	const known = remembered();
	$effect(() => {
		if (!visibility.data) return;
		try {
			localStorage.setItem(storageKey, JSON.stringify(visibility.data.hidden ?? []));
		} catch {
			// Private browsing: the page still bounces once the server answers.
		}
	});

	$effect(() => {
		const hidden = visibility.data ? (visibility.data.hidden ?? []) : known;
		const replaced = replacedRoutePath(page.url.pathname, hidden);
		if (replaced) {
			void goto(resolveAppPath(replaced), { replaceState: true });
		} else if (isRemovedRoute(page.url.pathname) || isHiddenAreaRoute(page.url.pathname, hidden)) {
			void goto(resolveAppPath('/publications'), { replaceState: true });
		}
	});
</script>
