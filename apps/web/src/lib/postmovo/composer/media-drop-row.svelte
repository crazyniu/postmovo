<script lang="ts">
	// PostMovo fork: the way in for a picture or a video, open in the post itself.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		/** Files are being dragged and would land here. */
		receiving?: boolean;
		disabled?: boolean;
		onChoose: () => void;
		onLibrary: () => void;
	}

	let { receiving = false, disabled = false, onChoose, onLibrary }: Props = $props();
</script>

<div
	class={[
		'mb-3 flex min-h-12 items-center gap-1 rounded-lg border border-dashed pe-1.5 transition-colors',
		receiving ? 'border-primary bg-primary/5' : 'hover:border-muted-foreground/50'
	]}
	data-testid="composer-media-drop"
>
	<button
		type="button"
		class="flex min-h-12 min-w-0 flex-1 items-center gap-2 rounded-lg px-3 text-start text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-50"
		{disabled}
		onclick={onChoose}
	>
		<ThemeIcon role="image-add" class="size-4 shrink-0" />
		<span class="min-w-0">{m.media_upload_drop_title()}</span>
	</button>
	<Button variant="ghost" size="sm" {disabled} onclick={onLibrary}>
		<ThemeIcon role="media" class="size-3.5" />{m.media_picker_library()}
	</Button>
</div>
