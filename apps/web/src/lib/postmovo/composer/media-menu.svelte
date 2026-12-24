<script lang="ts">
	// PostMovo fork: the composer's picture button. It opens the two ways in.
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		id?: string;
		/** Why no file can be added now. */
		blocked?: string;
		/** Why only the library is closed, such as while files upload. */
		libraryBlocked?: string;
		onChoose: () => void;
		onLibrary: () => void;
	}

	let { id, blocked = '', libraryBlocked = '', onChoose, onLibrary }: Props = $props();
</script>

<Tip label={blocked}>
	{#snippet trigger(tipProps)}
		<!-- A disabled button gets no pointer events, so the wrapper carries its tooltip. -->
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<span {...tipProps} tabindex={blocked ? 0 : undefined} class="inline-flex">
			<DropdownMenu.Root>
				<DropdownMenu.Trigger disabled={!!blocked}>
					{#snippet child({ props })}
						<button
							{...props}
							{id}
							type="button"
							class="flex size-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:cursor-not-allowed disabled:opacity-50 md:size-7"
							aria-label={m.media_picker_add_media()}
							data-testid="composer-add-media"
						>
							<ThemeIcon role="image" class="size-3.5" />
						</button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="start">
					<DropdownMenu.Item onSelect={onChoose}>
						<ThemeIcon role="upload" class="size-4" />{m.media_upload_device()}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						disabled={!!libraryBlocked}
						reason={libraryBlocked}
						onSelect={onLibrary}
					>
						<ThemeIcon role="media" class="size-4" />{m.media_picker_library()}
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</span>
	{/snippet}
</Tip>
