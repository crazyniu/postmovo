/** The current time, refreshed twice a minute for labels such as "3 minutes ago". */
export function relativeClock() {
	let now = $state(Date.now());
	$effect(() => {
		const interval = window.setInterval(() => (now = Date.now()), 30_000);
		return () => window.clearInterval(interval);
	});
	return {
		get ms() {
			return now;
		}
	};
}
