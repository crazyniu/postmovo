import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page.
const home: typeof en = {
	meta: {
		title: 'Social-Media-Planungstool, {trial} Tage kostenlos - PostMovo',
		description:
			'Plane Beiträge und Videos für {count} soziale Netzwerke in einem Kalender, selbst oder über ChatGPT und Claude. Die ersten {trial} Tage sind kostenlos.'
	},
	hero: {
		title: 'Plane und veröffentliche deine Social-Media-Beiträge [an einem Ort]',
		sub: 'Schreib einen Beitrag einmal, plane ihn für {count} Netzwerke ein, beantworte Kommentare und sieh, was funktioniert. Mach es selbst oder überlass es ChatGPT oder Claude.',
		cta: 'Kostenlos starten',
		note: 'Die ersten {trial} Tage kostenlos',
		channelsLabel: 'Unterstützte Kanäle'
	},
	film: {
		watch: 'Video ansehen',
		title: 'PostMovo in {seconds} Sekunden',
		description:
			'Ein kurzes Video ohne Sprache: einen Beitrag einmal schreiben, für jedes Netzwerk anpassen, alle über einen Kalender erreichen, einen KI-Assistenten Videos planen und Kommentare beantworten lassen, dasselbe vom Handy aus tun, sehen, was funktioniert hat, und alles auf dem eigenen Server betreiben.'
	},
	core: {
		heading: 'Die wichtigsten Funktionen',
		learnMore: 'Mehr erfahren',
		publish: {
			label: 'Veröffentlichen',
			title: 'Plane die Woche und veröffentliche pünktlich',
			text: 'Sieh alle Beiträge in einem Kalender. Gib jedem Kanal eine eigene Warteschlange mit eigenen Posting-Zeiten, und PostMovo veröffentlicht pünktlich.'
		},
		create: {
			label: 'Erstellen',
			title: 'Halte jede Idee fest und mach aus den besten Beiträge',
			text: 'Speichere Ideen, sobald sie dir kommen, versieh sie mit Tags und mach Beiträge daraus, wenn du so weit bist.'
		},
		community: {
			label: 'Inbox',
			title: 'Beantworte Kommentare an einem Ort',
			text: 'Lies und beantworte Kommentare aus deinen Kanälen in einer Liste, mit gespeicherten Antworten für die Fragen, die jede Woche kommen.'
		},
		insights: {
			label: 'Analysen',
			title: 'Sieh, was funktioniert',
			text: 'Sieh, wie deine Kanäle und Beiträge laufen, finde heraus, was gut ankam, und exportiere einen Bericht, wenn du einen brauchst.'
		}
	},
	more: {
		heading: 'Und noch mehr',
		collaborate: {
			title: 'Teamarbeit',
			text: 'Hol dein Team in einen Workspace mit Rollen und lass Beiträge auf die Freigabe warten, bevor sie rausgehen.'
		},
		agents: {
			title: 'KI-Assistenten',
			text: 'Verbinde ChatGPT, Claude, Cursor und andere Assistenten. Sie entwerfen und planen Beiträge in deinem Workspace.'
		},
		api: {
			title: 'API und Automatisierung',
			text: 'Eine REST-API, Webhooks, ein TypeScript-SDK, eine CLI und ein n8n-Node für alles, was du automatisieren willst.'
		}
	},
	channels: {
		title: 'Verbinde deine Kanäle'
	},
	assistant: {
		eyebrow: 'MCP · API · Agenten',
		title: 'Plane und poste [mit deinem KI-Assistenten]',
		text: 'Verbinde PostMovo mit ChatGPT oder Claude und steuere deine Beiträge im Chat. Beim Verbinden erlaubst du einen Workspace oder alle.',
		askLabel: 'Fragen:',
		ask: '„Welche Beiträge liefen diesen Monat am besten?“ Dein Assistent liest die Zahlen aus PostMovo.',
		planLabel: 'Planen:',
		plan: 'Mach aus dem, was funktioniert hat, die Beiträge für nächste Woche.',
		postLabel: 'Posten:',
		post: 'Die Beiträge landen in deiner Warteschlange, zu den Zeiten, die du festgelegt hast.',
		learnMore: 'Mehr erfahren',
		docs: 'Zur Doku',
		chatPrompt:
			'Plane die drei Shorts dieser Woche für YouTube, TikTok und Instagram, eins pro Tag um 18 Uhr.',
		chatReply:
			'Erledigt. Ich habe deine drei Videos gefunden, für jedes Netzwerk eine Caption geschrieben und sie für Mo, Mi und Fr um 18:00 Uhr eingeplant. Gib die für YouTube bitte noch in PostMovo frei.',
		chatDone: 'In PostMovo geplant',
		chatApp: {
			using: 'Nutzt PostMovo',
			newChat: 'Neuer Chat',
			search: 'Chats suchen',
			library: 'Bibliothek',
			ask: 'Frag irgendetwas'
		}
	},
	youtube: {
		title: 'Du gibst jeden YouTube-Upload und jede Antwort frei',
		text: 'PostMovo nutzt YouTube API Services, um deine Videos zu veröffentlichen und ihre Kommentare und Zahlen zu zeigen. Ohne dein Ja geht nichts an YouTube.',
		approve: {
			title: 'Du prüfst jedes Video',
			text: 'Du meldest dich bei PostMovo an, prüfst Video, Titel und Einstellungen und planst oder veröffentlichst selbst. Auch jede Antwort auf einen Kommentar schickst du selbst ab.'
		},
		assistants: {
			title: 'KI-Assistenten und Apps fragen zuerst',
			text: 'Was ChatGPT, Claude, die API, die CLI oder n8n für YouTube planen, wartet, bis du es in PostMovo freigibst. Ändern sich Video, Text oder Einstellungen, wirst du noch einmal gefragt.'
		},
		data: {
			title: 'Du bestimmst, wer deine Daten sieht',
			text: 'Ein Assistent oder eine App sieht deinen YouTube-Kanal, Kommentare und Zahlen nur, wenn du die Verbindung erlaubst, und nur in den Workspaces, die du auswählst. Du kannst den Zugriff jederzeit beenden.'
		},
		privacy: 'Datenschutzerklärung lesen',
		docs: 'So läuft die Freigabe ab'
	},
	resources: {
		eyebrow: 'Ressourcen',
		title: 'Lernen, entwickeln und Hilfe bekommen',
		text: 'Anleitungen für bessere Beiträge, Dokumentation für die Entwicklung mit PostMovo und Hilfe, wenn du sie brauchst.'
	},
	facts: {
		eyebrow: 'Keine Überraschungen',
		title: 'Die Zahlen vorweg',
		text: 'Was PostMovo abdeckt und was es kostet, bevor du dich registrierst.',
		button: 'Preise ansehen',
		networks: 'soziale Netzwerke zum Veröffentlichen',
		assistants: 'KI-Assistenten und -Agenten zum Verbinden',
		trial: 'Tage kostenlos testen',
		price: 'im Monat für {essentialsChannels} Kanäle, oder {yearly} im Jahr'
	},
	cta: {
		title: 'Bring deine Social-Media-Beiträge [in den Zeitplan]',
		note: 'Die ersten {trial} Tage sind kostenlos. Registrieren geht ohne Karte.'
	},
	faq: {
		title: 'Häufige Fragen',
		items: [
			{
				question: 'Was ist PostMovo?',
				answer: [
					'PostMovo ist ein Planungstool für Social Media. Du schreibst einen Beitrag einmal, wählst die Kanäle aus, und PostMovo veröffentlicht ihn auf jedem Kanal zur geplanten Zeit. Kommentare und Ergebnisse landen wieder am selben Ort.',
					'Du kannst Beiträge auch von einem KI-Assistenten wie ChatGPT oder Claude planen, schreiben und terminieren lassen. Alles landet in einem Kalender.'
				]
			},
			{
				question: 'Welche sozialen Netzwerke unterstützt PostMovo?',
				answer: [
					'PostMovo veröffentlicht auf {channels}.',
					'{live} davon kannst du schon heute verbinden, darunter YouTube, Discord, Bluesky, Mastodon, Tumblr und WordPress. Die anderen folgen, sobald das jeweilige Netzwerk unsere App freigibt.'
				]
			},
			{
				question: 'Kann ich denselben Inhalt auf mehreren Netzwerken gleichzeitig posten?',
				answer: [
					'Ja. Schreib einen Beitrag einmal, wähl die Kanäle aus, und PostMovo legt für jeden eine eigene Version an. So kannst du Caption, Medien oder Einstellungen pro Netzwerk ändern, bevor der Beitrag rausgeht.'
				]
			},
			{
				question: 'Können KI-Assistenten wie ChatGPT oder Claude über PostMovo posten?',
				answer: [
					'Ja. Füge deinem Assistenten eine MCP-URL ({mcpUrl}) hinzu, melde dich bei PostMovo an und erlaube einen Workspace oder alle. Danach kann der Assistent deine Kanäle auflisten, Beiträge entwerfen, sie einplanen und über die Ergebnisse berichten.',
					'Bei YouTube wartet jedes Video und jede Antwort auf einen Kommentar, bis du sie in PostMovo freigibst.'
				]
			},
			{
				question: 'Hat PostMovo eine API und Webhooks?',
				answer: [
					'Ja. Zu jedem Konto gehören die REST-API für Beiträge, Medien und Kanäle, Webhooks für Ereignisse bei Beiträgen und Kanälen, ein TypeScript-SDK, eine CLI und ein n8n-Node.',
					'YouTube-Videos und Antworten, die über die API kommen, warten, bis du sie in PostMovo freigibst.'
				]
			},
			{
				question: 'Welche Statistiken zeigt PostMovo?',
				answer: [
					'Der Bereich „Analysen“ zeigt Aufrufe, Interaktionen, Follower und mehr für jeden Beitrag und Kanal, direkt aus der offiziellen API des jeweiligen Netzwerks. Du kannst einen PDF-Bericht exportieren oder eine Zusammenfassung als Beitrag teilen.'
				]
			},
			{
				question: 'Kann ich im Team arbeiten?',
				answer: [
					'Ja. In den Tarifen Team und Agency gibt es unbegrenzt viele Teammitglieder, Zugriffsstufen und die Freigabe von Inhalten. So kann ein Beitrag auf die Prüfung warten, bevor er rausgeht.'
				]
			},
			{
				question: 'Was kostet PostMovo?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
