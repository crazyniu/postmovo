// Dragging on the calendar: a planned post moves to another day or time, a
// draft without a day takes one, and a dated draft loses its own again. Each
// can be undone from the message that tells of it.
import { CalendarDate } from '@internationalized/date';
import { defaultDraftTime, draftScheduleAt } from '#lib/calendar/draft-plan.ts';
import { planDraft } from '#lib/calendar/plan-draft.ts';
import { workspaceScheduleMoveToDate } from '#lib/components/compose/schedule-timezone.ts';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { refreshPublishViews, rescheduleVariant, unplanDraft } from './api.ts';
import {
	calendarGroupText,
	minutesFromOffset,
	minutesInZone,
	zonedInstant,
	type CalendarGroup
} from './calendar.ts';
import { postName, shortName } from './post-title.ts';
import { dayInZone, type Publication } from './queue.ts';

interface Context {
	canEdit: boolean;
	timeZone: string;
	formatDateTime: (at: string | undefined) => string;
}

function calendarDate(day: string): CalendarDate {
	const [year, month, date] = day.split('-').map(Number);
	return new CalendarDate(year, month, date);
}

export class CalendarMoves {
	/** The entry on its way, or the draft from the "No date" list. */
	entry = $state.raw<CalendarGroup>();
	draft = $state.raw<Publication>();
	/** Where it would land: the day, and in a week the minute. */
	target = $state.raw<{ day: string; minutes?: number }>();
	/** The key of the entry, or the id of the draft, that is being saved. */
	busy = $state('');
	/** How far below its top the entry was taken. */
	#grip = 0;
	#context: () => Context;

	constructor(context: () => Context) {
		this.#context = context;
	}

	get active(): boolean {
		return Boolean(this.entry || this.draft);
	}
	/** A dated draft may lose its day; a post that waits for its time keeps one. */
	get losesDate(): boolean {
		return this.entry?.status === 'draft';
	}
	movable(entry: CalendarGroup): boolean {
		const waits = entry.status === 'queued' || entry.status === 'draft';
		return this.#context().canEdit && waits && !this.busy;
	}

	start(event: DragEvent, item: { entry: CalendarGroup } | { draft: Publication }) {
		this.entry = 'entry' in item ? item.entry : undefined;
		this.draft = 'draft' in item ? item.draft : undefined;
		const card = event.currentTarget;
		this.#grip =
			this.entry && card instanceof HTMLElement
				? event.clientY - card.getBoundingClientRect().top
				: 0;
		if (!event.dataTransfer) return;
		event.dataTransfer.effectAllowed = 'move';
		event.dataTransfer.setData('text/plain', this.entry?.key ?? this.draft?.id ?? '');
	}
	end() {
		this.entry = undefined;
		this.draft = undefined;
		this.target = undefined;
	}

	/** The moment a drop on the day means; nothing in the past, or where the clocks skip it. */
	#landing(day: string, minutes?: number): string {
		const { timeZone } = this.#context();
		let at = '';
		if (minutes !== undefined) {
			at = zonedInstant(day, minutes, timeZone).toISOString();
			if (minutesInZone(at, timeZone) !== minutes) return '';
		} else if (this.entry) {
			// On another day of the month a post keeps its time of day.
			at = workspaceScheduleMoveToDate(this.entry.at, calendarDate(day), timeZone) ?? '';
		} else {
			const now = new Date();
			const planned = draftScheduleAt(
				calendarDate(day),
				defaultDraftTime(day, dayInZone(now, timeZone), minutesInZone(now.toISOString(), timeZone)),
				timeZone
			);
			if ('scheduledAt' in planned) at = planned.scheduledAt;
		}
		return at && Date.parse(at) > Date.now() ? at : '';
	}
	#minutesAt(event: DragEvent, column: HTMLElement): number {
		const box = column.getBoundingClientRect();
		return minutesFromOffset(event.clientY - this.#grip - box.top, box.height, 15);
	}
	over(event: DragEvent, day: string, column?: HTMLElement) {
		if (!this.active) return;
		const minutes = column && this.#minutesAt(event, column);
		if (!this.#landing(day, minutes)) {
			if (this.target?.day === day) this.target = undefined;
			return;
		}
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		if (this.target?.day !== day || this.target.minutes !== minutes) this.target = { day, minutes };
	}
	leave(event: DragEvent, cell: HTMLElement, day: string) {
		if (event.relatedTarget instanceof Node && cell.contains(event.relatedTarget)) return;
		if (this.target?.day === day) this.target = undefined;
	}
	drop(event: DragEvent, day: string, column?: HTMLElement) {
		const { entry, draft } = this;
		const at = this.active && this.#landing(day, column && this.#minutesAt(event, column));
		this.end();
		if (!at) return;
		event.preventDefault();
		if (entry) void this.#move(entry, at);
		else if (draft) void this.#plan(draft, at);
	}
	dropOnUndated() {
		const { entry } = this;
		this.end();
		if (entry?.status === 'draft') void this.#unplan(entry.publication);
	}

	async #run(key: string, work: () => Promise<void>, failure: string) {
		this.busy = key;
		try {
			await work();
		} catch (cause) {
			showToast(toUserMessage(cause, failure), 'error');
		} finally {
			this.busy = '';
		}
	}
	// Every network of the entry moves with it, one after the other, each from
	// the revision the one before left.
	async #move(entry: CalendarGroup, at: string, undoing = false): Promise<void> {
		if (at === entry.at) return;
		await this.#run(
			entry.key,
			async () => {
				let saved = entry.publication;
				for (const rendition of entry.renditions) {
					saved = await rescheduleVariant(saved, rendition.id, at);
				}
				const title = shortName(calendarGroupText(entry) || m.common_untitled_post());
				const text = m.calendar_rescheduled({ title, date: this.#context().formatDateTime(at) });
				const back = () => void this.#move({ ...entry, at, publication: saved }, entry.at, true);
				showToast(
					text,
					'success',
					undoing ? undefined : { actionLabel: m.common_undo(), onAction: back }
				);
			},
			m.calendar_reschedule_failed()
		);
	}
	// A draft that takes a day stays a draft.
	async #plan(draft: Publication, at: string): Promise<void> {
		await this.#run(
			draft.id,
			async () => {
				const title = postName(draft) || m.common_untitled_post();
				const saved = await planDraft(
					{
						id: draft.id,
						workspaceId: draft.workspace_id,
						revision: draft.revision,
						title,
						scheduledAt: ''
					},
					at,
					this.#context().timeZone
				);
				if (!saved) return;
				refreshPublishViews(draft.workspace_id);
				const date = this.#context().formatDateTime(at);
				showToast(m.calendar_draft_planned({ title: shortName(title), date }), 'success', {
					actionLabel: m.common_undo(),
					onAction: () => void this.#unplan(saved, true)
				});
			},
			m.calendar_plan_draft_failed()
		);
	}
	async #unplan(draft: Publication, undoing = false): Promise<void> {
		await this.#run(
			draft.id,
			async () => {
				await unplanDraft(draft);
				if (!undoing) showToast(m.postmovo_calendar_date_removed(), 'success');
			},
			m.calendar_reschedule_failed()
		);
	}
}
