<script lang="ts">
	// A post written by hand, without an assistant.
	import { Button } from '@openpost/ui/components/button';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import HomeCard from './home-card.svelte';

	function startPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}
</script>

<HomeCard icon="send" name={m.common_posts()} testId="home-write">
	<h2 class="font-medium">{m.postmovo_home_write_title()}</h2>
	<div class="flex flex-wrap gap-2">
		<Button
			variant="outline"
			href={resolveAppPath('/')}
			onclick={startPost}
			data-testid="home-new-post">{m.common_new_post()}</Button
		>
		<Button variant="outline" href={resolveAppPath('/create/templates')}
			>{m.common_templates()}</Button
		>
	</div>
</HomeCard>
