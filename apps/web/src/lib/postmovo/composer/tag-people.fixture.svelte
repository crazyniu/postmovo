<script lang="ts">
	import TagPeople from './tag-people.svelte';

	let { start }: { start: Record<string, string> } = $props();
	// svelte-ignore state_referenced_locally
	let tags = $state({ ...start });
</script>

<TagPeople
	files={Object.keys(tags).map((id) => ({ id, mimeType: 'image/jpeg', tags: tags[id] }))}
	maximum={20}
	onChange={(id, next) => (tags[id] = next)}
/>
<output data-testid="tags">{JSON.stringify(tags)}</output>
