import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`). Prices arrive with their currency sign ("$5"), so never type a number or a
// sign next to one. Essentials and Team stay in English; the free plan is "der kostenlose Tarif".
const pricing: typeof en = {
	meta: {
		title: 'PostMovo-Preise: {free} Kanäle kostenlos, danach {price} pro Kanal',
		description:
			'PostMovo ist für bis zu {free} Kanäle kostenlos. Danach kostet Essentials {essentials} und Team {team} pro Kanal und Monat; jährliche Zahlung spart {months} Monate.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo ist für bis zu {free} Kanäle kostenlos. Bezahlte Tarife gibt es ab {price} pro Kanal und Monat, bei jährlicher Abrechnung ab {yearly}.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '[Preise], die sich nach deinen Kanälen richten',
		text: 'Starte kostenlos mit bis zu {free} Kanälen. Danach zahlst du pro verbundenem Kanal, und jeder weitere Kanal kostet weniger.'
	},
	controls: {
		plans: 'Tarife',
		channelCount: 'Anzahl der Kanäle',
		fewer: 'Weniger Kanäle',
		more: 'Mehr Kanäle',
		oneChannel: '1 Kanal',
		channels: '{count} Kanäle',
		billing: 'Abrechnung',
		monthly: 'Monatlich',
		yearly: 'Jährlich',
		save: '{months} Monate sparen'
	},
	plans: {
		recommended: 'Empfohlen',
		freeSub: 'Bis zu {free} Kanäle',
		perMonth: '/Monat',
		billedYearly: '{total} jährlich abgerechnet',
		billedMonthly: 'monatlich abgerechnet',
		// Read by screen readers on each card's button: "Jetzt starten im Tarif Team".
		ctaLabel: '{cta} im Tarif {plan}',
		note: 'Jedes Konto startet im kostenlosen Tarif. Team kannst du {trial} Tage lang kostenlos testen, ohne Karte. Wechsle in der App in einen bezahlten Tarif, wenn du mehr Kanäle brauchst oder dein Team dazuholen willst.',
		free: {
			name: 'Kostenlos',
			tagline: 'Für den Einstieg und zum Ausprobieren aller Kanäle, die dir wichtig sind.',
			listLabel: 'Enthalten:',
			features: [
				'Bis zu {free} Kanäle, ohne X',
				'Planung mit Kalender und Warteschlange',
				'{posts} geplante Beiträge pro Kanal',
				'1 geplanter Thread',
				'{ideas} Ideen, dazu Tags und Vorlagen',
				'Community-Posteingang',
				'Analysen',
				'KI-Agenten über MCP',
				'REST-API, CLI und SDK mit 1 API-Schlüssel',
				'1 Nutzer'
			],
			cta: 'Kostenlos starten'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'Für Creator und Unternehmen, die auf mehr Kanälen veröffentlichen.',
			listLabel: 'Alles aus dem kostenlosen Tarif, plus:',
			features: [
				'So viele Kanäle, wie du bezahlst',
				'X-Kanäle',
				'Unbegrenzt viele geplante Beiträge, Threads und Ideen',
				'Kanalgruppen',
				'1 Nutzer',
				'{essentialsKeys} API-Schlüssel und mehr API-Anfragen'
			],
			cta: 'Jetzt starten'
		},
		team: {
			name: 'Team',
			tagline: 'Für Teams und Agenturen, die gemeinsam planen, prüfen und veröffentlichen.',
			listLabel: 'Alles aus Essentials, plus:',
			features: [
				'Unbegrenzt viele Teammitglieder',
				'Zugriffsstufen',
				'Freigabe von Inhalten',
				'Mehrere Workspaces',
				'{teamKeys} API-Schlüssel und die meisten API-Anfragen'
			],
			cta: 'Jetzt starten'
		}
	},
	volume: {
		title: 'Jeder weitere Kanal kostet weniger',
		text: 'Deine ersten Kanäle kosten den vollen Preis. Über {first} Kanäle hinaus ist jeder weitere Kanal günstiger, sodass der Durchschnittspreis pro Kanal sinkt, je mehr Kanäle du verbindest. Die Preise gelten pro Kanal und Monat bei monatlicher Abrechnung; bei jährlicher Abrechnung sparst du {months} Monate.',
		channels: 'Kanäle',
		each: 'je {price}'
	},
	compare: {
		title: 'Alle Tarife im Vergleich',
		lede: 'KI-Agenten, die API, der Posteingang und die Analysen sind in jedem Tarif dabei. Bezahlte Tarife bringen mehr Kanäle, Extras beim Veröffentlichen und Teamarbeit.',
		feature: 'Funktion',
		from: '{price} pro Kanal und Monat',
		included: 'Enthalten',
		notIncluded: 'Nicht enthalten',
		values: {
			upTo: 'Bis zu {free}',
			perChannel: 'Preis pro Kanal',
			unlimited: 'Unbegrenzt',
			several: 'Mehrere'
		},
		groups: {
			create: {
				name: 'Erstellen',
				rows: {
					ideas: 'Ideen-Board',
					tags: 'Tags',
					templates: 'Vorlagen für Beiträge',
					drafts: 'Entwürfe'
				}
			},
			publish: {
				name: 'Veröffentlichen',
				rows: {
					channels: 'Kanäle',
					xChannels: 'X-Kanäle',
					posts: 'Geplante Beiträge pro Kanal',
					threads: 'Geplante Threads',
					calendar: 'Kalender mit Drag-and-drop',
					queue: 'Warteschlange und Posting-Zeiten für jeden Kanal',
					versions: 'Eigene Version jedes Beitrags für jeden Kanal',
					firstComment: 'Ersten Kommentar planen',
					shortLinks: 'Kurzlinks mit Klick-Tracking',
					groups: 'Kanalgruppen',
					media: 'Mediathek'
				}
			},
			community: {
				name: 'Community',
				rows: {
					inbox: 'Kommentare in einem Posteingang beantworten',
					savedReplies: 'Gespeicherte Antworten',
					score: 'Kommentar-Score'
				}
			},
			insights: {
				name: 'Analysen',
				rows: {
					insights: 'Analysen zu Kanälen und Beiträgen',
					reports: 'Berichte als PDF und Markdown',
					goal: 'Posting-Ziel und Serie'
				}
			},
			collaborate: {
				name: 'Teamarbeit',
				rows: {
					users: 'Nutzer',
					access: 'Zugriffsstufen',
					approval: 'Freigabe von Inhalten',
					workspaces: 'Workspaces'
				}
			},
			agents: {
				name: 'KI-Agenten und Entwickler',
				rows: {
					mcp: 'MCP-Server für Claude, ChatGPT, Cursor und mehr',
					api: 'REST-API und TypeScript-SDK',
					apiKeys: 'API-Schlüssel pro Person',
					apiRequests: 'API-Anfragen pro Monat für jeden der ersten 10 Kanäle',
					cli: 'CLI und n8n-Node',
					webhooks: 'Webhooks'
				}
			},
			support: {
				name: 'Support',
				rows: {
					email: 'E-Mail-Support'
				}
			}
		}
	},
	faq: {
		title: 'Häufige Fragen',
		items: [
			{
				question: 'Ist PostMovo kostenlos?',
				answer: [
					'Ja. Im kostenlosen Tarif verbindest du bis zu {free} Kanäle und planst Beiträge, ohne etwas zu zahlen. Bezahlte Tarife gibt es ab {price} pro Kanal und Monat, bei jährlicher Abrechnung ab {yearly}.'
				]
			},
			{
				question: 'Gibt es eine kostenlose Testphase?',
				answer: [
					'Ja. Jedes Konto kann in der App einmal eine {trial}-tägige Testphase des Team-Tarifs starten, ohne Kreditkarte. Danach bist du wieder im kostenlosen Tarif: Deine Kanäle bleiben verbunden, und alle über die ersten {free} hinaus sind gesperrt, bis du in einen bezahlten Tarif wechselst.'
				]
			},
			{
				question: 'Was zählt als Kanal?',
				answer: [
					'Jedes Konto, auf dem du postest: ein YouTube-Kanal, ein TikTok-Konto, eine Facebook-Seite. Drei YouTube-Kanäle zählen als drei.'
				]
			},
			{
				question: 'Wie ändert sich der Preis mit mehr Kanälen?',
				answer: [
					'Die ersten {first} Kanäle kosten den vollen Preis, jeder weitere Kanal kostet weniger. Die Tabelle auf dieser Seite zeigt den Preis für jede Staffel.'
				]
			},
			{
				question: 'Soll ich monatlich oder jährlich zahlen?',
				answer: [
					'Beides geht. Bei jährlicher Abrechnung zahlst du {paid} Monate für ein ganzes Jahr. Ein Essentials-Kanal kostet dann umgerechnet {yearly} statt {price} im Monat.'
				]
			},
			{
				question: 'Was ist der Unterschied zwischen Essentials und Team?',
				answer: [
					'Essentials ist für eine Person. Team bringt zusätzlich unbegrenzt viele Teammitglieder, Zugriffsstufen, die Freigabe von Inhalten und mehrere Workspaces.'
				]
			},
			{
				question: 'Kann ich später Kanäle hinzufügen oder entfernen?',
				answer: [
					'Ja. Du kannst deinem Tarif jederzeit Kanäle hinzufügen oder welche entfernen. Der Preis richtet sich nach ihrer Zahl.'
				]
			},
			{
				question: 'Sind KI-Agenten enthalten?',
				answer: [
					'Ja, in jedem Tarif, auch im kostenlosen. MCP-Server, CLI und API kosten nichts extra, sodass Claude, ChatGPT oder jeder andere Agent für dich planen kann.'
				]
			},
			{
				question: 'Wer kümmert sich um Mehrwertsteuer und Sales Tax?',
				answer: [
					'Die Zahlungen wickelt unser Reseller ab, der sich auch um Mehrwertsteuer und Sales Tax kümmert. Kündigen kannst du jederzeit in den Einstellungen.'
				]
			},
			{
				question: 'Gibt es Erstattungen?',
				answer: ['Ja. Die Erstattungsrichtlinie unten erklärt, wann und wie.']
			}
		]
	},
	refund: 'Erstattungsrichtlinie lesen'
};

export default pricing;
