// PostMovo fork: the time zone Publish shows its times in. It starts as the
// workspace's; a person may view the queue and calendar in another one on
// their device, as Buffer's time zone menu. Schedules stay in the workspace's.

/** The zone's city, as the menu names it: "Asia/Taipei" is "Taipei". */
export function zoneCity(zone: string): string {
	return zone.split('/').at(-1)?.replaceAll('_', ' ') || zone;
}

function known(zone: string): boolean {
	try {
		new Intl.DateTimeFormat('en', { timeZone: zone });
		return true;
	} catch {
		return false;
	}
}

/** Where this device keeps the zone a person chose for a workspace. */
export function viewZoneKey(workspaceId: string): string {
	return `postmovo.publish.time-zone.${workspaceId}`;
}

/** The zone to show: the stored choice while it is a real zone, else the workspace's. */
export function viewTimeZone(stored: string | null, workspaceZone: string): string {
	return stored && known(stored) ? stored : workspaceZone;
}

/**
 * The first of `others` whose clock reads differently from `zone`'s at that
 * moment, or nothing: Taipei and Shanghai need no second line.
 */
export function zoneElsewhere(at: string, zone: string, others: readonly string[]): string {
	const clock = (timeZone: string) => new Date(at).toLocaleString('sv', { timeZone });
	return others.find((other) => known(other) && clock(other) !== clock(zone)) ?? '';
}
