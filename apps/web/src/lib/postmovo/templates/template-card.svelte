<script lang="ts">
	// PostMovo fork: one template in the library. Buffer shows each as a sample
	// post; here the post is from the workspace's own channel when it has one,
	// so the card looks like what the person would publish.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';

	export type TemplateAuthor = { name: string; platform: string; avatarUrl?: string | null };

	let {
		icon,
		title,
		text,
		author,
		onopen
	}: {
		icon: ThemeIconRole;
		title: string;
		text: string;
		/** The channel the sample post is shown from. */
		author?: TemplateAuthor;
		onopen: () => void;
	} = $props();
</script>

<button
	type="button"
	class="grid content-start gap-2 rounded-xl border bg-card p-4 text-start transition-colors hover:border-primary/50 focus-visible:outline-2 focus-visible:outline-ring"
	onclick={onopen}
>
	<span class="grid size-8 place-items-center rounded-lg bg-primary/10 text-primary">
		<ThemeIcon role={icon} class="size-4" />
	</span>
	<span class="font-medium">{title}</span>
	{#if author}
		<span class="mt-1 grid gap-2 rounded-lg border bg-background p-3" data-testid="template-sample">
			<span class="flex min-w-0 items-center gap-2">
				<SocialAccountAvatar
					name={author.name}
					platform={author.platform}
					avatarUrl={author.avatarUrl}
					size="sm"
				/>
				<span class="truncate text-xs font-medium">{author.name}</span>
			</span>
			<span class="line-clamp-4 text-xs break-words whitespace-pre-line text-muted-foreground"
				>{text}</span
			>
		</span>
	{:else}
		<span class="line-clamp-3 text-sm break-words text-muted-foreground"
			>{text.replace(/\s*\n\s*/g, ' ')}</span
		>
	{/if}
</button>
