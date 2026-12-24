// The product film on the home page. It is drawn in code: see `film/README.md`.
// Give the files new names when the film changes, or visitors keep the old one for a day.

/** Whether the home page shows it. Off: the page and what search engines read leave it out. */
export const filmShown: boolean = false;

export const film = {
	seconds: 46,
	uploaded: '2026-12-23T12:00:00+00:00',
	width: 1920,
	height: 1080,
	/** The whole film with sound, and a smaller one for phones. */
	src: '/film/postmovo.mp4',
	srcSmall: '/film/postmovo-720.mp4',
	/** A few silent moments of it, for the still page. */
	preview: '/film/postmovo-preview.mp4',
	poster: '/film/poster.webp',
	posterSmall: '/film/poster-960.webp'
} as const;

/** The film's length as players write it. */
export const filmTime = `${Math.floor(film.seconds / 60)}:${String(film.seconds % 60).padStart(2, '0')}`;
