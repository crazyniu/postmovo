import type en from '../en/channels';

// Channels index (`index`) and channel page (`page`) texts. Filled in by the page: `{name}` (the
// channel's name), `{formats}` / `{formatsText}` (what it publishes, from `pages.formats`),
// `{names}` (channel names joined with "und"), `{open}` (open channels joined with "oder"),
// `{count}` (how many networks), `{free}` (how many channels are free) and `{pricing}` (the price
// sentence). `{name}` always follows a preposition ("für {name}", "auf {name}", "bei {name}") or
// stands alone, never in a hyphenated compound, so every channel name fits.
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count} KANÄLE',
		title: 'Alle Kanäle, ein Kalender',
		lead: 'Plane Beiträge und Videos für {count} Netzwerke, gib jedem eine eigene Version und sieh, was funktioniert hat. Manche Netzwerke müssen unsere App erst freigeben, bevor Kunden sie verbinden können; wir öffnen sie, sobald die Freigaben da sind.',
		// The mark on each channel's card.
		availableNow: 'Jetzt verfügbar',
		openingSoon: 'Folgt bald',
		band: {
			title: 'Ein Beitrag, alle Kanäle',
			text: 'Verbinde deine Kanäle und plane deinen ersten Beitrag in wenigen Minuten. Für bis zu {free} Kanäle ist das kostenlos.'
		},
		faq: [
			{
				question: 'Welche Kanäle kann ich heute verbinden?',
				answer: [
					'Schon heute offen: {names}. Die anderen folgen, sobald das jeweilige Netzwerk unsere App freigibt; auf ihren Seiten siehst du den aktuellen Stand.'
				]
			},
			{
				question: 'Warum muss ein Netzwerk PostMovo freigeben?',
				answer: [
					'Viele Netzwerke prüfen Apps, bevor sie im Namen ihrer Nutzer veröffentlichen dürfen. Wir öffnen einen solchen Kanal erst, wenn diese Prüfung abgeschlossen ist. So funktioniert das, was du verbindest, genau wie beschrieben.'
				]
			},
			{
				question: 'Kann ich denselben Inhalt auf mehreren Kanälen posten?',
				answer: [
					'Ja. Schreib einen Beitrag, wähl die Kanäle aus und gib jedem eigenen Text, eigene Medien und eigene Einstellungen, bevor du planst.'
				]
			},
			{
				question: 'Was kostet ein Kanal?',
				answer: ['{pricing}']
			},
			{
				question: 'Fehlt ein Netzwerk?',
				answer: ['Schlag es uns in der App vor, im Dialog zum Verbinden eines Kanals.']
			}
		]
	},
	page: {
		title: 'Planungstool für {name}: {formatsText}',
		lead: 'Plane {formatsText} für {name} gebündelt ein, lass deinen KI-Agenten die Entwürfe schreiben und verwalte alle Kommentare in einem Dashboard. PostMovo verbindet KI-Entwürfe mit echten Analysen, damit dein Kanal auf {name} weiterläuft, ohne dass du danebensitzen musst.',
		leadPublish:
			'Plane {formatsText} für {name} gebündelt ein, lass deinen KI-Agenten die Entwürfe schreiben und sieh sie in einem Kalender neben deinen anderen Kanälen. So läuft dein Kanal auf {name} weiter, ohne dass du danebensitzen musst.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: 'Jetzt verfügbar',
		opensWhenApproved: 'Verfügbar, sobald {name} unsere App freigibt',
		// Names the four cards under the headline for screen readers.
		cardsLabel: 'Funktionen für {name}',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: 'Viele Beiträge für {name} auf einmal planen',
				text: 'Stell in wenigen Minuten {formatsText} für einen ganzen Monat in die Warteschlange. Gib {name} eigene Posting-Zeiten, und PostMovo hält den Kanal aktiv, ohne Erinnerungen und ohne Hektik in letzter Minute.'
			},
			planner: {
				title: 'Content-Planer für {name} mit KI',
				text: 'Lass Claude, ChatGPT oder Codex die Beiträge einer Woche für {name} entwerfen. Sie schreiben Captions in deinem Ton und legen sie als Entwürfe in deinen Kalender, bereit zum Prüfen.'
			},
			inbox: {
				title: 'Jeden Kommentar auf {name} in einem Posteingang beantworten',
				text: 'Schluss mit dem Springen zwischen Tabs. Lies und beantworte Kommentare auf {name} direkt in PostMovo, mit gespeicherten Antworten und einem Filter für die, die dich brauchen.'
			},
			everyNetwork: {
				title: 'Auf {name} und in jedem anderen Netzwerk posten',
				text: 'Schreib einmal und gib {name} und deinen anderen Kanälen eine eigene Version desselben Beitrags, jeweils mit eigenem Text, eigenen Medien und eigenen Einstellungen.'
			},
			analytics: {
				title: 'Analysen für {name}, die wirklich helfen',
				text: 'Sieh, welche Beiträge auf {name} Aufrufe und Interaktionen bringen, vergleiche sie fair und plane mehr von dem, was schon funktioniert.'
			},
			teams: {
				title: 'Für Teams gemacht',
				text: 'Lade Teammitglieder ein und lege fest, wer Beiträge für {name} schreibt und wer sie freigibt.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title:
				'Beiträge für {name} vorbereiten, einplanen und die Interaktionen steigern: alles in einer App',
			text: 'Ein Planungstool für {name} sollte mehr können, als pünktlich zu posten. PostMovo vereint deinen KI-Agenten, einen gemeinsamen Content-Kalender, einen Posteingang für Kommentare und echte Zahlen. So läuft dein gesamter Marketing-Workflow für {name} in einem Fenster statt in fünf.',
			textPublish:
				'Ein Planungstool für {name} sollte mehr können, als pünktlich zu posten. PostMovo vereint deinen KI-Agenten, einen gemeinsamen Content-Kalender und Freigaben im Team. So läuft dein gesamter Workflow für {name} in einem Fenster statt in fünf.',
			allInOne: {
				title: 'Das All-in-one-Marketing-Tool für {name}',
				text: 'Plane {formatsText} im Wochen- oder Monatskalender, entwirf Captions mit KI und gib Beiträge im Team frei. Alles in einem Fenster, gemacht für Teams, die wirklich liefern.'
			},
			ai: {
				title: 'Content für {name} mit KI viel schneller erstellen',
				text: 'Nie mehr leere Eingabefelder. Verbinde Claude, ChatGPT oder Codex über MCP, und sie schreiben Captions für {name} in deinem Ton und legen sie in deinen Content-Kalender, bereit zum Planen oder Prüfen.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: 'Inhalte für {name} auch in jedem anderen Netzwerk posten',
				text: 'Schreib einen Beitrag und veröffentliche ihn mit einem einzigen Klick auf {names}. Jedes Netzwerk bekommt eine eigene Caption, eigene Medien und eigene Einstellungen.'
			},
			approvals: {
				title: 'Freigaben im Team, ganz ohne Tabelle',
				text: 'Lade Editoren, Freigeber und Kunden ein. Lege fest, wer Beiträge für {name} schreibt und wer sie freigibt, und lauf Freigaben nicht länger in Chatverläufen hinterher.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: 'Sieh, was auf {name} funktioniert',
				text: 'Sieh Aufrufe und Interaktionen pro Beitrag, sortiere nach den erfolgreichsten und plane mehr davon.'
			},
			inbox: {
				title: 'Alles in einem Posteingang',
				text: 'Verwalte {name} neben den Kanälen, auf denen dein Publikum antwortet, und beantworte Kommentare in einem Posteingang.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt:
				'Plane für nächste Woche Beiträge für {name} zu unserer Frühlingskarte und leg sie auf die nächsten freien Zeiten.',
			reply:
				'Ich habe fünf Beiträge für {name} entworfen und sie von Montag bis Freitag in deine Warteschlange gelegt.',
			firstPost: 'Der Frühling ist da, und unsere neue Speisekarte auch 🌸',
			secondPost: 'Hinter den Kulissen: unser erstes Shooting bei Sonnenaufgang'
		},
		youtube: {
			ai: 'Verbinde Claude, ChatGPT oder Codex über MCP, und sie schreiben Titel und Beschreibungen für YouTube in deinem Ton und speichern sie als Entwürfe. Jeden Upload gibst du in PostMovo frei.',
			prompt:
				'Plane für nächste Woche YouTube-Videos zu unserer Frühlingskarte und speichere sie als Entwürfe.',
			reply:
				'Ich habe fünf YouTube-Entwürfe für Montag bis Freitag gespeichert. Öffne sie in PostMovo und gib jeden einzeln frei.',
			bulk: 'Füge beliebig viele Beiträge zur Warteschlange für YouTube hinzu oder zieh Entwürfe in den Kalender. Dein KI-Agent kann die Entwürfe für eine ganze Woche vorbereiten, und du gibst jeden einzeln frei.',
			assistant:
				'Dein Assistent kann sie vorbereiten. Verbinde ihn mit dem MCP-Server von PostMovo und bitte ihn um YouTube-Entwürfe. Dann öffnest du jeden Entwurf in PostMovo und planst oder veröffentlichst ihn selbst. Deine YouTube-Kommentare, Zahlen und Kanaldetails sieht der Assistent nicht.',
			api: 'Ja, für Entwürfe. REST-API, SDK und CLI erstellen YouTube-Entwürfe mit Video, Titel und Beschreibung. Jeden Upload gibst du in PostMovo frei, und Webhooks melden dir, wenn das Video veröffentlicht ist.'
		},
		limits: {
			title: '{name}: Zeichenlimit und Mediengrenzen',
			text: 'Das passt in einen Beitrag auf {name}. PostMovo prüft jeden Beitrag gegen diese Grenzen, bevor du ihn planst.',
			rows: {
				text: 'Zeichen',
				images: 'Bilder pro Beitrag',
				video: 'Video',
				comments: 'Kommentare in PostMovo',
				insights: 'Zahlen unter „Analysen“',
				deletes: 'Gesendeten Beitrag löschen'
			},
			yes: 'Ja',
			no: 'Nein',
			all: 'Alle Mediengrenzen'
		},
		networks: {
			facebook: {
				connect: 'Melde dich mit Facebook an und wähle eine Seite, die du verwaltest.',
				rule: 'Ein Beitrag fasst mehrere Fotos oder ein Video. In eine Story passt ein einziges Foto oder Video.'
			},
			instagram: {
				connect:
					'Du brauchst ein Business- oder Creator-Konto. Melde dich mit Instagram an oder über Facebook, wenn das Konto mit einer Seite verknüpft ist.',
				rule: 'Ein Karussell kann Fotos und Videos mischen. Eine Story erscheint ohne Bildunterschrift.'
			},
			threads: {
				connect: 'Melde dich mit deinem Threads-Konto an.',
				rule: 'Ein Emoji zählt als mehr als ein Zeichen, und ein längerer Text kann als Thread erscheinen.'
			},
			linkedin: {
				connect:
					'Melde dich mit LinkedIn an und poste in deinem Profil oder auf einer Seite, die du verwaltest.',
				rule: 'Neben Bildern und Video kann ein Beitrag ein PDF-, Word- oder PowerPoint-Dokument enthalten. Die weiteren Beiträge eines Threads erscheinen als Kommentare.'
			},
			bluesky: {
				connect:
					'Gib deinen Handle und ein App-Passwort ein. Du erstellst es in Bluesky unter Settings › Privacy and security › App passwords.',
				rule: 'Ein Beitrag enthält entweder Bilder oder ein Video. Ein animiertes GIF wird als Video gepostet.'
			},
			x: {
				connect:
					'Melde dich mit X an. Für Beiträge auf X brauchst du einen bezahlten PostMovo-Tarif.',
				rule: 'Jeder Link zählt gleich viel, egal wie lang er ist. Konten mit X Premium können viel längere Beiträge schreiben.'
			},
			tiktok: {
				connect: 'Melde dich mit einem privaten oder geschäftlichen TikTok-Konto an.',
				rule: 'Ein Beitrag ist ein Video oder eine Reihe von Fotos, nie nur Text.'
			},
			youtube: {
				connect: 'Melde dich mit Google an und wähle den Kanal.',
				rule: 'Jeder Upload ist ein Video mit Titel. Kurze Videos im Hochformat oder im Quadrat erscheinen als Shorts.'
			},
			googlebusiness: {
				connect:
					'Melde dich mit dem Google-Konto an, das das Profil verwaltet, und wähle den Standort.',
				rule: 'Eine Neuigkeit kann auch ein Angebot oder eine Veranstaltung sein. Google prüft jede, bevor sie erscheint.'
			},
			pinterest: {
				connect: 'Verbinde ein Unternehmenskonto bei Pinterest.',
				rule: 'Jeder Pin kommt auf eine deiner Pinnwände, und ein Video-Pin braucht ein Titelbild.'
			},
			mastodon: {
				connect: 'Gib die Adresse deines Servers ein und melde dich dort an.',
				rule: 'Jeder Link zählt gleich viel, egal wie lang er ist. Dein Server kann eigene Grenzen setzen.'
			},
			discord: {
				connect:
					'Füge den PostMovo-Bot einem Server hinzu, den du verwaltest, oder füge eine Webhook-Adresse ein.',
				rule: 'PostMovo sendet hier nur Nachrichten; Antworten bleiben in Discord.'
			},
			telegram: {
				connect:
					'Füge den PostMovo-Bot deinem Kanal oder deiner Gruppe als Admin hinzu, der posten darf, und sende dort einen Befehl.',
				rule: 'Der Text unter einem Bild oder Video hat eine kürzere Grenze. Was nicht hineinpasst, folgt als zweite Nachricht.'
			},
			slack: {
				connect:
					'Erlaube PostMovo in deinem Slack-Workspace und wähle dann die Kanäle für deine Beiträge.',
				rule: 'Lade PostMovo zuerst in einen privaten Kanal ein. Es sendet deine Beiträge und liest deine Unterhaltungen nicht.'
			},
			tumblr: {
				connect:
					'Melde dich mit Tumblr an. Beiträge landen in deinem Hauptblog, wenn du keinen anderen wählst.',
				rule: 'Ein Beitrag enthält Bilder oder ein Video.'
			},
			wordpress: {
				connect:
					'Gib die Adresse deiner Website, deinen Benutzernamen und ein Anwendungspasswort aus Users › Profile ein.',
				rule: 'Ein Beitrag braucht einen Titel. Aus Markdown werden Überschriften, Listen und Links.'
			},
			devto: {
				connect: 'Füge einen API-Schlüssel aus Settings › Extensions bei DEV ein.',
				rule: 'Ein Artikel braucht einen Titel und kann Tags haben. Das Titelbild ist ein Link zu einem Bild.'
			},
			hashnode: {
				connect: 'Füge dein Zugriffstoken ein. Der Blog braucht Hashnode Pro.',
				rule: 'Ein Artikel braucht einen Titel und erscheint in dem Blog, den du wählst.'
			},
			nostr: {
				connect: 'Gib deinen privaten Schlüssel ein. PostMovo speichert ihn verschlüsselt.',
				rule: 'Ein Relay kann eine eigene, kürzere Grenze setzen.'
			},
			twitch: {
				connect: 'Melde dich mit Twitch an. PostMovo schreibt in den Chat deines eigenen Kanals.',
				rule: 'Eine Nachricht ist eine Zeile Text ohne Bilder.'
			},
			kick: {
				connect: 'Melde dich mit Kick an. PostMovo schreibt in den Chat deines eigenen Kanals.',
				rule: 'Eine Nachricht ist eine Zeile Text ohne Bilder.'
			},
			dribbble: {
				connect: 'Melde dich mit Dribbble an. Dein Konto muss Shots hochladen dürfen.',
				rule: 'Ein Shot ist ein Bild im Format 4:3 mit Titel und kann Tags haben.'
			},
			whop: {
				connect: 'Füge einen API-Schlüssel aus dem Entwickler-Dashboard von Whop ein.',
				rule: 'Jeder Beitrag geht in ein Forum, das du wählst.'
			},
			listmonk: {
				connect: 'Gib die Adresse deines Servers und einen API-Benutzer aus Admin › Users ein.',
				rule: 'Eine Kampagne braucht einen Betreff und eine Liste.'
			},
			pixelfed: {
				connect: 'Gib die Adresse deines Servers ein und melde dich dort an.',
				rule: 'Ein Beitrag ist ein Foto oder ein Album. Dein Server kann eigene Grenzen setzen.'
			},
			peertube: {
				connect:
					'Gib die Adresse deines Servers, deinen Benutzernamen und dein Passwort ein. PostMovo speichert das Passwort nicht.',
				rule: 'Ein Video braucht einen Titel und einen Kanal. Es erscheint, sobald dein Server es verarbeitet hat.'
			},
			lemmy: {
				connect: 'Gib die Adresse deines Servers, deinen Benutzernamen und dein Passwort ein.',
				rule: 'Jeder Beitrag braucht einen Titel und eine Community, deren Regeln gelten. Er enthält Text, einen Link oder ein Bild.'
			},
			piefed: {
				connect: 'Gib die Adresse deines Servers, deinen Benutzernamen und dein Passwort ein.',
				rule: 'Jeder Beitrag braucht einen Titel und eine Community, deren Regeln gelten. Er enthält Text, einen Link oder ein Bild.'
			}
		},
		band: {
			title: '{name} ohne Stress',
			text: 'Entwirf die Beiträge für {name} einen Monat im Voraus und plane sie so ein, dass sie zur richtigen Zeit live gehen. So bleibt dir mehr Zeit für das, was du liebst.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'Wie richte ich mit PostMovo automatische Beiträge auf {name} ein?',
				answer:
					'Verbinde dein Konto bei {name} unter „Kanäle“, lege die Posting-Zeiten fest und füge dann Beiträge zur Warteschlange für {name} hinzu. Jeder Beitrag bekommt die nächste freie Zeit, und PostMovo veröffentlicht ihn zu dieser Zeit.'
			},
			bulk: {
				question: 'Wie plane ich mehrere Beiträge für {name} auf einmal?',
				answer:
					'Füge beliebig viele Beiträge zur Warteschlange für {name} hinzu oder zieh Entwürfe in den Kalender. Du kannst auch deinen KI-Agenten bitten, eine ganze Woche in einer einzigen Anfrage zu entwerfen und einzuplanen.'
			},
			formats: {
				question: 'Was kann ich auf {name} veröffentlichen?',
				answer:
					'{formats}. Der Beitragseditor zeigt die Einstellungen, die {name} unterstützt, und prüft Länge und Medienlimits, bevor du planst.'
			},
			available: {
				question: 'Ist {name} schon verfügbar?',
				answerOpen: 'Ja. Du kannst {name} schon heute verbinden.',
				answerDraft:
					'Ja. Du kannst {name} heute verbinden. Solange {name} das direkte Posten prüft, kommen deine Beiträge als Entwürfe in deinem {name}-Posteingang an, und du veröffentlichst sie in der App.',
				answerLater:
					'{name} wird für Kunden geöffnet, sobald {name} unsere App freigibt. Starte jetzt kostenlos mit {open} und verbinde {name}, sobald es so weit ist.'
			},
			free: {
				question: 'Gibt es ein kostenloses Planungstool für {name}?',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} gehört zu den bezahlten Tarifen. Sie kosten ab {price} pro Kanal und Monat, bei jährlicher Abrechnung ab {yearly}. Der kostenlose Tarif umfasst {free} andere Kanäle.'
			},
			analytics: {
				question: 'Welche Analysen zeigt PostMovo für {name}?',
				answer:
					'Aufrufe, Interaktionen und Follower-Entwicklung für deinen Kanal auf {name} und für jeden Beitrag, dazu einen Bericht zum Exportieren.'
			},
			assistant: {
				question:
					'Kann ich Beiträge für {name} mit Claude oder einem anderen KI-Assistenten planen?',
				answer:
					'Ja. Verbinde deinen Assistenten mit dem MCP-Server von PostMovo und lass ihn Beiträge für {name} entwerfen oder einplanen. Alles erscheint in deinem Kalender, wo du es vorher prüfen kannst.'
			},
			api: {
				question: 'Hat PostMovo eine öffentliche API zum Planen von Beiträgen für {name}?',
				answer:
					'Ja. REST-API, SDK und CLI erstellen und planen Beiträge für {name} genauso wie die App, und Webhooks melden dir, wenn sie veröffentlicht sind.'
			}
		}
	}
};

export default channels;
