<script lang="ts">
	import { toUserMessage } from '#lib/errors.ts';
	import { Button } from '@openpost/ui/components/button';
	import type { OIDCProvider } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { currentArrival } from '#lib/postmovo/sign-up-origin.ts';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		providers,
		returnPath,
		disabled = false,
		signup = false,
		onstart,
		onerror
	}: {
		providers: OIDCProvider[];
		returnPath: string;
		disabled?: boolean;
		signup?: boolean;
		onstart?: () => void;
		onerror?: (message: string) => void;
	} = $props();

	let loadingProviderID = $state('');

	function startURL(provider: OIDCProvider) {
		const query = new URLSearchParams({ return_path: returnPath });
		if (signup) query.set('signup', 'true');
		// A provider's button can make the account, so it takes along what brought the person.
		const origin = currentArrival();
		if (origin) {
			query.set('origin', 'true');
			for (const [part, value] of Object.entries(origin)) query.set(part, value);
		}
		return `/api/v1/auth/oidc/${encodeURIComponent(provider.id)}/start?${query}`;
	}

	async function start(provider: OIDCProvider) {
		loadingProviderID = provider.id;
		onstart?.();
		try {
			const url = startURL(provider);
			window.location.assign(url);
		} catch (cause) {
			loadingProviderID = '';
			onerror?.(toUserMessage(cause, m.auth_sso_start_failed()));
		}
	}
</script>

<!-- PostMovo fork: Postiz's layout, a "Continue with" label over one row of
light provider buttons that each name only the provider. -->
<div class="space-y-3">
	<p class="text-sm">{m.postmovo_auth_continue_with()}</p>
	<div class="flex flex-wrap gap-2">
		{#each providers as provider (provider.id)}
			<Button
				type="button"
				variant="outline"
				class="h-13 min-w-[8rem] flex-1 gap-1.5 rounded-[10px] border-transparent bg-foreground text-base text-background hover:bg-foreground/90 hover:text-background md:h-13 [@media(pointer:coarse)]:h-13"
				aria-label={m.auth_sso_continue_with({ provider: provider.name })}
				disabled={disabled || Boolean(loadingProviderID)}
				onclick={() => void start(provider)}
			>
				{#if loadingProviderID === provider.id}
					<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
				{:else if provider.id === 'google'}
					<svg class="size-5" viewBox="0 0 18 18" aria-hidden="true">
						<path
							fill="#4285F4"
							d="M17.64 9.205c0-.638-.057-1.252-.164-1.841H9v3.482h4.844a4.14 4.14 0 0 1-1.797 2.715v2.258h2.909c1.702-1.567 2.684-3.874 2.684-6.614Z"
						/>
						<path
							fill="#34A853"
							d="M9 18c2.43 0 4.468-.806 5.956-2.181l-2.91-2.258c-.805.54-1.835.859-3.046.859-2.344 0-4.328-1.585-5.037-3.714H.956v2.332A9 9 0 0 0 9 18Z"
						/>
						<path
							fill="#FBBC05"
							d="M3.963 10.706A5.42 5.42 0 0 1 3.681 9c0-.592.102-1.168.282-1.706V4.962H.956A9 9 0 0 0 0 9c0 1.452.347 2.827.956 4.038l3.007-2.332Z"
						/>
						<path
							fill="#EA4335"
							d="M9 3.58c1.321 0 2.507.454 3.44 1.346l2.581-2.582C13.464.892 11.426 0 9 0A9 9 0 0 0 .956 4.962l3.007 2.332C4.672 5.165 6.656 3.58 9 3.58Z"
						/>
					</svg>
				{:else if provider.id === 'apple'}
					<svg class="size-5" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
						<path
							d="M12.152 6.896c-.948 0-2.415-1.078-3.96-1.04-2.04.027-3.91 1.183-4.961 3.014-2.117 3.675-.546 9.103 1.519 12.09 1.013 1.454 2.208 3.09 3.792 3.039 1.52-.065 2.09-.987 3.935-.987 1.831 0 2.35.987 3.96.948 1.637-.026 2.676-1.48 3.676-2.948 1.156-1.688 1.636-3.325 1.662-3.415-.039-.013-3.182-1.221-3.22-4.857-.026-3.04 2.48-4.494 2.597-4.559-1.429-2.09-3.623-2.324-4.39-2.376-2-.156-3.675 1.09-4.61 1.09zM15.53 3.83c.843-1.012 1.4-2.427 1.245-3.83-1.207.052-2.662.805-3.532 1.818-.78.896-1.454 2.338-1.273 3.714 1.338.104 2.715-.688 3.559-1.701"
						/>
					</svg>
				{:else}
					<ThemeIcon role="organization" class="size-4" aria-hidden="true" />
				{/if}
				{provider.name}
			</Button>
		{/each}
	</div>
</div>
