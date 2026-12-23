import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{free}` and `{year}` are filled in by the page.
const shell: typeof en = {
	skipToContent: 'Zum Inhalt springen',
	// The button says the current language by its own name; this names the control for screen readers.
	language: 'Sprache',
	nav: {
		home: 'PostMovo-Startseite',
		primary: 'Hauptnavigation',
		openMenu: 'Menü öffnen',
		closeMenu: 'Menü schließen',
		login: 'Anmelden',
		signup: 'Für {price} starten',
		pricing: 'Preise',
		menus: {
			features: 'Funktionen',
			integrations: 'Integrationen',
			resources: 'Ressourcen'
		},
		features: {
			publish: {
				title: 'Veröffentlichen',
				text: 'Beiträge per Drag-and-drop im Kalender planen'
			},
			create: {
				title: 'Erstellen',
				text: 'Ideen auf einem Board sammeln und zu Beiträgen machen'
			},
			community: {
				title: 'Community',
				text: 'Kommentare aus deinen Kanälen in einem Posteingang beantworten'
			},
			insights: {
				title: 'Analysen',
				text: 'Sehen, welche Beiträge und Kanäle am besten laufen'
			},
			collaborate: {
				title: 'Teamarbeit',
				text: 'Team einladen und Beiträge vor dem Veröffentlichen freigeben'
			},
			agents: {
				title: 'KI-Agenten',
				text: 'Lass Claude, ChatGPT oder Cursor für dich planen'
			},
			mcp: {
				title: 'MCP-Server',
				text: 'Eine URL verbindet jeden MCP-Client'
			}
		},
		allFeatures: 'Alle Funktionen ansehen',
		integrations: {
			channels: 'Kanäle',
			allChannels: 'Alle Kanäle ansehen',
			agents: 'KI-Agenten',
			allAgents: 'Alle KI-Agenten ansehen',
			developers: 'Entwickler'
		},
		resources: {
			blog: {
				title: 'Blog',
				text: 'Ratgeber zu Planung, KI-Agenten und Wachstum'
			},
			news: {
				title: 'Neuigkeiten',
				text: 'Neue Kanäle und Funktionen, sobald sie da sind'
			},
			docs: {
				title: 'Entwickler-Doku',
				text: 'Verbinde PostMovo mit deinen Agenten, Skripten und Apps'
			},
			mcpSetup: {
				title: 'MCP einrichten',
				text: 'Schritt-für-Schritt-Anleitungen für jeden KI-Client'
			},
			support: {
				title: 'Support',
				text: 'Konto, Abrechnung und Anfragen zu Kanälen'
			}
		}
	},
	footer: {
		ready: {
			title: 'Bereit loszulegen?',
			// Each entry is one line.
			lines: [
				'Bau deine Social-Media-Präsenz mit PostMovo aus.',
				'Plane Beiträge, werte sie aus und bleib im Austausch mit deiner Community.'
			]
		},
		tagline: 'Social-Media-Planer mit KI-Agenten für Gründer und kleine Teams.',
		columns: {
			features: 'Funktionen',
			channels: 'Kanäle',
			agents: 'KI-Agenten',
			resources: 'Ressourcen',
			company: 'Unternehmen'
		},
		links: {
			blog: 'Blog',
			news: 'Neuigkeiten',
			docs: 'Doku',
			n8n: 'n8n-Node',
			sdk: 'TypeScript-SDK',
			pricing: 'Preise',
			contact: 'Kontakt',
			terms: 'Nutzungsbedingungen',
			privacy: 'Datenschutz',
			refunds: 'Erstattungen',
			dataDeletion: 'Datenlöschung'
		},
		rights: '© {year} PostMovo. Alle Rechte vorbehalten.'
	},
	cta: {
		title: 'Bereit loszulegen?',
		text: 'Verbinde deine Kanäle und plane deinen ersten Beitrag in wenigen Minuten. Für bis zu {free} Kanäle ist das kostenlos.',
		button: 'Für {price} starten'
	}
};

export default shell;
