import type en from '../en/pages';

// Browser-tab and search-result texts of the feature and channel pages, and the words for what
// each channel publishes. `{count}` (how many networks), `{name}` (a channel's name), `{trial}`
// (how many days are free), `{formats}` (from `formats.*.title`) and `{formatsText}` (from
// `formats.*.text`) are filled in by the page. German nouns keep their capitals inside a
// sentence, so `title` and `text` are the same words.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: 'Startseite',
	features: {
		publish: {
			title: 'Social-Media-Kalender und Beitragsplaner - PostMovo',
			description:
				'Plane die Woche per Drag-and-drop im Kalender, gib jedem Kanal eine eigene Warteschlange mit Posting-Zeiten und veröffentliche überall von einem Ort aus.'
		},
		create: {
			title: 'Ideen-Board für Social-Media-Content - PostMovo',
			description:
				'Sammle Beitragsideen auf einem Board, versieh sie mit Tags, nutze Vorlagen und mach aus den besten Ideen eine Version für jeden Kanal, wenn du so weit bist.'
		},
		community: {
			title: 'Social-Media-Posteingang für Kommentare - PostMovo',
			description:
				'Lies und beantworte Kommentare aus deinen Kanälen in einem Posteingang, mit gespeicherten Antworten für häufige Fragen, damit keine tagelang wartet.'
		},
		insights: {
			title: 'Social-Media-Analysen und Berichte - PostMovo',
			description:
				'Sieh Aufrufe, Interaktionen, Follower und Wiedergabezeit deiner Kanäle, finde per Sortierung die besten Beiträge und exportiere Berichte als PDF oder Markdown.'
		},
		collaborate: {
			title: 'Social-Media-Freigabeprozess für Teams - PostMovo',
			description:
				'Lade dein Team ein, lege fest, wer schreibt und wer freigibt, und prüfe jeden Beitrag, bevor er rausgeht, in einem gemeinsamen Workspace.'
		}
	},
	featuresIndex: {
		title: 'Social-Media-Management-Tool: alle Funktionen - PostMovo',
		description:
			'Alles, was PostMovo kann: Content-Kalender, Ideen-Board, ein Posteingang für Kommentare, Analysen und Berichte, Freigaben, KI-Agenten und API.'
	},
	// The page that lists every channel.
	channels: {
		title: 'Überall gleichzeitig posten: {count} soziale Netzwerke - PostMovo',
		description:
			'Schreib einen Beitrag, passe ihn je Netzwerk an und plane ihn überall auf einmal: YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram und mehr.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'Social-Media-MCP-Server für KI-Agenten - PostMovo',
		description:
			'Über den MCP-Server von PostMovo planen und posten Claude, ChatGPT, Cursor, Codex und jeder MCP-Client. Eine URL einfügen, anmelden, kein API-Schlüssel nötig.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: 'Planer für {name}: {formats} - PostMovo',
		titleShort: 'Planer für {name}, {trial} Tage kostenlos - PostMovo',
		description:
			'Plane {formatsText} für {name} in einem Kalender und lass sie von deinem KI-Agenten entwerfen. {trial} Tage kostenlos.',
		descriptionWithInsights:
			'Plane {formatsText} für {name} in einem Kalender, mit Entwürfen deines KI-Agenten, und sieh, was ankam. {trial} Tage kostenlos.'
	},
	// What each channel publishes. `title` stands alone as a label or ends a heading; `text` sits
	// inside a sentence ("Plane Videos und Shorts für YouTube gebündelt ein").
	formats: {
		facebook: { title: 'Beiträge, Reels und Stories', text: 'Beiträge, Reels und Stories' },
		instagram: {
			title: 'Beiträge, Reels, Karussells und Stories',
			text: 'Beiträge, Reels, Karussells und Stories'
		},
		threads: {
			title: 'Beiträge, Threads und Karussells',
			text: 'Beiträge, Threads und Karussells'
		},
		linkedin: {
			title: 'Beiträge, Dokumente und Umfragen',
			text: 'Beiträge, Dokumente und Umfragen'
		},
		bluesky: { title: 'Beiträge, Threads und Videos', text: 'Beiträge, Threads und Videos' },
		x: { title: 'Beiträge, Threads und Umfragen', text: 'Beiträge, Threads und Umfragen' },
		tiktok: { title: 'Videos und Foto-Karussells', text: 'Videos und Foto-Karussells' },
		youtube: { title: 'Videos und Shorts', text: 'Videos und Shorts' },
		googlebusiness: { title: 'Updates, Angebote und Events', text: 'Updates, Angebote und Events' },
		pinterest: { title: 'Pins und Video-Pins', text: 'Pins und Video-Pins' },
		mastodon: { title: 'Beiträge und Threads', text: 'Beiträge und Threads' },
		discord: { title: 'Kanalankündigungen', text: 'Kanalankündigungen' },
		telegram: { title: 'Kanalbeiträge', text: 'Kanalbeiträge' },
		slack: { title: 'Kanalnachrichten', text: 'Kanalnachrichten' },
		tumblr: { title: 'Texte, Fotos und Videos', text: 'Texte, Fotos und Videos' },
		wordpress: { title: 'Blogbeiträge', text: 'Blogbeiträge' },
		devto: { title: 'Artikel', text: 'Artikel' },
		nostr: { title: 'Notizen und Fotos', text: 'Notizen und Fotos' },
		twitch: { title: 'Chatnachrichten', text: 'Chatnachrichten' },
		kick: { title: 'Chatnachrichten', text: 'Chatnachrichten' },
		dribbble: { title: 'Shots', text: 'Shots' },
		whop: { title: 'Forenbeiträge', text: 'Forenbeiträge' },
		listmonk: { title: 'E-Mail-Newsletter', text: 'E-Mail-Newsletter' },
		pixelfed: { title: 'Fotos und Alben', text: 'Fotos und Alben' },
		peertube: { title: 'Videos', text: 'Videos' },
		lemmy: { title: 'Diskussionen, Links und Bilder', text: 'Diskussionen, Links und Bilder' },
		piefed: { title: 'Diskussionen, Links und Bilder', text: 'Diskussionen, Links und Bilder' }
	}
};

export default pages;
