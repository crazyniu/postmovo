import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo-Preise: ab {price} im Monat für {essentialsChannels} Kanäle',
		description:
			'Essentials kostet {essentials} im Monat für {essentialsChannels} Kanäle, Team {team} für {teamChannels}, Agency {agency} für {agencyChannels}. Die ersten {trial} Tage sind kostenlos, jährliche Zahlung spart {months} Monate.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'Die Tarife beginnen bei {price} im Monat oder {yearly} im Jahr für {essentialsChannels} Kanäle. In jedem Tarif sind die ersten {trial} Tage kostenlos.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'Ein [fester Preis] für alle deine Kanäle',
		text: 'Wähle den Tarif mit genug Kanälen. Alle Netzwerke, die Warteschlange und KI-Agenten sind in jedem dabei, und die ersten {trial} Tage sind kostenlos.'
	},
	controls: {
		plans: 'Tarife',
		channels: '{count} Kanäle',
		billing: 'Abrechnung',
		monthly: 'Monatlich',
		yearly: 'Jährlich',
		save: '{months} Monate sparen'
	},
	plans: {
		recommended: 'Empfohlen',
		perMonth: '/Monat',
		billedYearly: '{total} jährlich abgerechnet',
		billedMonthly: 'monatlich abgerechnet',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} im Tarif {plan}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'Die bezahlten Tarife starten bald. Bis dahin ist ein neues Konto für {free} Kanäle kostenlos und kann Team {trial} Tage lang ohne Karte testen.',
		note: 'Registrieren, Kanäle verbinden und Beiträge schreiben ist kostenlos und geht ohne Karte. Einen Tarif wählst du, wenn dein erster Beitrag rausgeht.',
		essentials: {
			name: 'Essentials',
			tagline: 'Für eine Person, die auf ein paar Kanälen veröffentlicht.',
			listLabel: 'Enthalten:',
			features: [
				'{essentialsChannels} Kanäle',
				'Alle Netzwerke, auch X',
				'Unbegrenzt viele geplante Beiträge und Threads',
				'{essentialsPosts} Beiträge pro Monat auf X',
				'Unbegrenzt viele Ideen',
				'Analysen',
				'Community-Posteingang',
				'API, MCP und CLI mit {essentialsKeys} API-Schlüsseln',
				'{essentialsStorage} für Medien',
				'1 Nutzer'
			],
			cta: 'Jetzt starten'
		},
		team: {
			name: 'Team',
			tagline: 'Für Teams, die gemeinsam planen, prüfen und veröffentlichen.',
			listLabel: 'Alles aus Essentials, plus:',
			features: [
				'{teamChannels} Kanäle',
				'Unbegrenzt viele Teammitglieder',
				'Zugriffsstufen',
				'Freigabe von Inhalten',
				'Mehrere Workspaces',
				'{teamPosts} Beiträge pro Monat auf X',
				'{teamKeys} API-Schlüssel und mehr API-Anfragen',
				'{teamStorage} für Medien'
			],
			cta: 'Jetzt starten'
		},
		agency: {
			name: 'Agency',
			tagline: 'Für Agenturen und Marken mit vielen Kanälen.',
			listLabel: 'Alles aus Team, plus:',
			features: [
				'{agencyChannels} Kanäle',
				'{agencyPosts} Beiträge pro Monat auf X',
				'{agencyKeys} API-Schlüssel und die meisten API-Anfragen',
				'{agencyStorage} für Medien'
			],
			cta: 'Jetzt starten'
		}
	},
	compare: {
		title: 'Alle Tarife im Vergleich',
		lede: 'Alle Netzwerke, KI-Agenten, die API, der Posteingang und die Analysen sind in jedem Tarif dabei. Der Unterschied liegt bei Kanälen, Personen und Workspaces.',
		feature: 'Funktion',
		from: '{price} im Monat',
		included: 'Enthalten',
		notIncluded: 'Nicht enthalten',
		values: {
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
					networks: 'Alle Netzwerke, auch X',
					posts: 'Geplante Beiträge und Threads',
					xPosts: 'Beiträge pro Monat auf X',
					calendar: 'Kalender mit Drag-and-drop',
					queue: 'Warteschlange und Posting-Zeiten für jeden Kanal',
					versions: 'Eigene Version jedes Beitrags für jeden Kanal',
					firstComment: 'Ersten Kommentar planen',
					shortLinks: 'Kurzlinks mit Klick-Tracking',
					groups: 'Kanalgruppen',
					media: 'Speicher für Medien'
				}
			},
			community: {
				name: 'Community',
				rows: {
					inbox: 'Kommentare in einem Posteingang beantworten',
					xReplies: 'Gelesene Antworten pro Monat auf X',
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
					apiRequests: 'API-Anfragen pro Monat, wenn alle Kanäle verbunden sind',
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
					'Registrieren, Kanäle verbinden und Beiträge schreiben kostet nichts. Veröffentlichen ist in den ersten {trial} Tagen kostenlos; danach beginnen die Tarife bei {price} im Monat für {essentialsChannels} Kanäle.'
				]
			},
			{
				question: 'Gibt es eine kostenlose Testphase?',
				answer: [
					'Ja, in jedem Tarif sind die ersten {trial} Tage kostenlos. Deine Karte gibst du an, wenn du den Tarif wählst. An dem Tag wird nichts abgebucht, und vor der ersten Zahlung schreiben wir dir eine E-Mail. Kündigst du vorher, zahlst du nichts.'
				]
			},
			{
				question: 'Was zählt als Kanal?',
				answer: [
					'Jedes Konto, auf dem du postest: ein YouTube-Kanal, ein TikTok-Konto, eine Facebook-Seite. Drei YouTube-Kanäle zählen als drei.'
				]
			},
			{
				question: 'Welcher Tarif passt zu mir?',
				answer: [
					'Essentials ist für eine Person mit bis zu {essentialsChannels} Kanälen. Team bringt zusätzlich unbegrenzt viele Teammitglieder, Zugriffsstufen, die Freigabe von Inhalten und mehrere Workspaces, mit {teamChannels} Kanälen. Agency bietet dasselbe für bis zu {agencyChannels} Kanäle.'
				]
			},
			{
				question: 'Was, wenn ich mehr Kanäle brauche?',
				answer: [
					'Wechsle jederzeit in den Einstellungen in den nächsten Tarif. Für den Rest des Zeitraums zahlst du nur die Differenz.'
				]
			},
			{
				question: 'Kann ich Kanäle später austauschen?',
				answer: [
					'Ja. Trenne einen Kanal und verbinde einen anderen, wann immer du willst. Es zählen nur die Kanäle, die gleichzeitig verbunden sind.'
				]
			},
			{
				question: 'Ist die Zahl der Beiträge begrenzt?',
				answer: [
					'Nur auf X, weil X für jeden Beitrag Geld verlangt. Dort umfasst Essentials {essentialsPosts} Beiträge im Monat, Team {teamPosts} und Agency {agencyPosts}; in der Testphase sind es {trialPosts}. Beiträge mit Link sind bei X teurer, deshalb gibt es sie als Paket: {linkPrice} für {linkPosts}.'
				]
			},
			{
				question: 'Sind KI-Agenten enthalten?',
				answer: [
					'Ja, in jedem Tarif. MCP-Server, CLI und API kosten nichts extra, sodass Claude, ChatGPT oder jeder andere Agent für dich planen kann.'
				]
			},
			{
				question: 'Soll ich monatlich oder jährlich zahlen?',
				answer: [
					'Beides geht. Bei jährlicher Abrechnung zahlst du {paid} Monate für ein ganzes Jahr, Essentials kostet dann {yearly} im Jahr.'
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
