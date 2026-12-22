<script lang="ts">
	// PostMovo fork: Insights › Export › Report (PDF). The report follows the
	// view on screen; the cover logo stays on this device for the workspace.
	import { untrack } from 'svelte';
	import { downloadBlob } from '@openpost/editor-shared/download-blob';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { buildReportPdf, type ReportContent, type ReportSection } from './report-pdf.ts';

	let {
		open = $bindable(false),
		workspaceId,
		defaultName,
		filename,
		content,
		showPerformance
	}: {
		open?: boolean;
		workspaceId: string;
		defaultName: string;
		filename: string;
		content: ReportContent;
		showPerformance: boolean;
	} = $props();

	const logoKey = $derived(`postmovo.report-logo.${workspaceId}`);
	const maxLogoBytes = 2 * 1024 * 1024;
	const maxLogoSide = 512;

	let name = $state('');
	let logo = $state('');
	let sections = $state<ReportSection[]>([]);
	let busy = $state(false);
	let failure = $state('');
	let fileInput = $state<HTMLInputElement | null>(null);

	const sectionOptions = $derived<{ id: ReportSection; label: string }[]>([
		{ id: 'summary', label: m.postmovo_report_section_summary() },
		{ id: 'top', label: m.analytics_top_posts() },
		...(showPerformance
			? [{ id: 'performance' as const, label: m.postmovo_report_section_performance() }]
			: [])
	]);

	// Each opening starts from the current view; later refreshes leave edits alone.
	$effect(() => {
		if (!open) return;
		untrack(() => {
			name = defaultName;
			sections = sectionOptions.map((option) => option.id);
			failure = '';
			try {
				logo = localStorage.getItem(logoKey) ?? '';
			} catch {
				logo = '';
			}
		});
	});

	function toggle(id: ReportSection, on: boolean) {
		sections = on ? [...sections, id] : sections.filter((item) => item !== id);
	}

	function loadImage(source: string) {
		return new Promise<HTMLImageElement>((resolve, reject) => {
			const image = new Image();
			image.onload = () => resolve(image);
			image.onerror = () => reject(new Error('image'));
			image.src = source;
		});
	}

	async function chooseLogo() {
		const file = fileInput?.files?.[0];
		if (fileInput) fileInput.value = '';
		if (!file) return;
		failure = '';
		if (!['image/png', 'image/jpeg'].includes(file.type) || file.size > maxLogoBytes) {
			failure = m.postmovo_report_logo_invalid();
			return;
		}
		const source = URL.createObjectURL(file);
		try {
			const image = await loadImage(source);
			const ratio = Math.min(1, maxLogoSide / Math.max(image.naturalWidth, image.naturalHeight));
			const canvas = document.createElement('canvas');
			canvas.width = Math.max(1, Math.round(image.naturalWidth * ratio));
			canvas.height = Math.max(1, Math.round(image.naturalHeight * ratio));
			canvas.getContext('2d')?.drawImage(image, 0, 0, canvas.width, canvas.height);
			logo = canvas.toDataURL('image/png');
			try {
				localStorage.setItem(logoKey, logo);
			} catch {
				// Storage full or blocked: the logo still works for this report.
			}
		} catch {
			failure = m.postmovo_report_logo_invalid();
		} finally {
			URL.revokeObjectURL(source);
		}
	}

	function removeLogo() {
		logo = '';
		try {
			localStorage.removeItem(logoKey);
		} catch {
			// Nothing stored.
		}
	}

	async function download(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !name.trim()) return;
		busy = true;
		failure = '';
		try {
			const pdf = await buildReportPdf({
				...content,
				name: name.trim(),
				logo: logo ? await loadImage(logo) : undefined,
				footer: m.postmovo_report_made_with({ name: appBranding.profile.display_name }),
				sections: sectionOptions.map((option) => option.id).filter((id) => sections.includes(id))
			});
			downloadBlob(pdf, `${filename}.pdf`);
			open = false;
		} catch {
			failure = m.postmovo_report_failed();
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md" data-testid="report-export-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_report_title()}</Dialog.Title>
			<Dialog.Description>{content.subtitle}</Dialog.Description>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={download}>
			<div class="grid gap-1.5">
				<Label for="report-name">{m.postmovo_report_name()}</Label>
				<Input id="report-name" bind:value={name} maxlength={120} required />
			</div>
			<div class="grid gap-1.5">
				<p class="text-sm font-medium">
					{m.postmovo_report_logo()}
					<span class="font-normal text-muted-foreground">{m.postmovo_report_logo_hint()}</span>
				</p>
				<div class="flex items-center gap-3">
					{#if logo}
						<img
							src={logo}
							alt=""
							class="size-11 rounded-lg border object-contain"
							data-testid="report-logo"
						/>
					{/if}
					<Input
						bind:ref={fileInput}
						type="file"
						accept="image/png,image/jpeg"
						class="sr-only"
						tabindex={-1}
						aria-hidden="true"
						onchange={chooseLogo}
						data-testid="report-logo-input"
					/>
					<Button type="button" variant="outline" size="sm" onclick={() => fileInput?.click()}>
						<ThemeIcon role="upload" class="size-4" />{logo
							? m.common_replace()
							: m.common_upload()}
					</Button>
					{#if logo}
						<Button type="button" variant="ghost" size="sm" onclick={removeLogo}
							>{m.common_remove()}</Button
						>
					{/if}
				</div>
			</div>
			<fieldset class="grid gap-1">
				<legend class="mb-1.5 text-sm font-medium">{m.postmovo_report_include()}</legend>
				{#each sectionOptions as option (option.id)}
					<label class="flex items-center gap-2.5 py-1 text-sm">
						<Checkbox
							checked={sections.includes(option.id)}
							onCheckedChange={(on) => toggle(option.id, on === true)}
						/>
						{option.label}
					</label>
				{/each}
			</fieldset>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !name.trim()}>
					<ThemeIcon role="download" class="size-4" />{m.postmovo_report_download()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
