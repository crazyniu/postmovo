import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'PostMovo-MCP-Server',
		title: 'Social-Media-MCP-Server für KI-Agenten',
		bullets: [
			'Funktioniert mit Claude, ChatGPT, Cursor, Codex und jedem MCP-Client',
			'Auf Zuruf für {count} Netzwerke planen und veröffentlichen',
			'Ein Prompt und eine Anmeldung im Browser. Kein API-Schlüssel'
		],
		cta: 'Loslegen',
		docs: 'Zur Doku',
		note: 'Mit PostMovo MCP nutzen KI-Agenten dein PostMovo-Konto über das Model Context Protocol. Bitte sorge dafür, dass immer ein Mensch mitprüft. Hier findest du alle [Anleitungen für KI-Agenten].'
	},
	what: {
		title: 'Was ist ein Social-Media-MCP-Server?',
		text: 'Über einen Social-Media-MCP-Server postet ein KI-Assistent für dich. Der Server von PostMovo stellt deine Kanäle, Beiträge, Medien, Kommentare und Zahlen als Tools bereit. So können Claude, ChatGPT oder Cursor auf deinen Wunsch entwerfen, planen und veröffentlichen.',
		ask: {
			title: 'Frag einfach in deinen Worten',
			text: 'Sag deiner KI, was wann gepostet werden soll. Sie schreibt, plant und veröffentlicht für dich.'
		},
		networks: {
			title: '{count} Netzwerke auf einmal',
			text: 'Poste aus einem einzigen Chat auf YouTube, TikTok, Instagram, LinkedIn, X und mehr.'
		},
		connect: {
			title: 'Einmal verbinden, mit einem Prompt',
			text: 'Nichts zu installieren. Gib ChatGPT, Claude, Cursor oder Codex einen Prompt und melde dich an.'
		},
		schedule: {
			title: 'Vorausplanen',
			text: 'Lass deine KI eine Woche voller Inhalte planen und die Zeiten wählen. PostMovo veröffentlicht pünktlich.'
		},
		results: {
			title: 'Ergebnisse und Kommentare',
			text: 'Deine KI kann die Zahlen deiner Beiträge und die Kommentare in deiner Inbox lesen und darauf antworten.'
		},
		account: {
			title: 'Bleibt in deinem Konto',
			text: 'Die Verbindung meldet sich mit deinem eigenen PostMovo-Konto an, für einen Workspace oder für alle.'
		}
	},
	tools: {
		title: 'Was kann PostMovo MCP?',
		text: 'Diese Tools bekommt deine KI. Der Lesezugriff reicht zum Nachsehen; der volle Zugriff umfasst auch die Tools, die Beiträge ändern oder etwas an ein Netzwerk senden.',
		tool: 'Tool',
		does: 'Was es macht',
		readOnly: 'Nur lesen',
		full: 'Voller Zugriff',
		yes: 'Ja',
		no: 'Nein',
		reference: 'Alle Beschreibungen stehen in der [Tool-Referenz].',
		list: {
			list_workspaces: 'Workspaces auflisten, die du nutzen kannst',
			list_accounts: 'Deine verbundenen Kanäle auflisten',
			list_posts: 'Beiträge nach Status oder Datum finden',
			get_post: 'Einen Beitrag und seine Varianten lesen',
			validate_post: 'Einen Beitrag nach den Regeln jedes Netzwerks prüfen',
			suggest_next_slot: 'Die nächste freie Posting-Zeit finden',
			get_post_metrics: 'Die Zahlen eines Beitrags lesen',
			list_inbox: 'Die Kommentare in deiner Inbox lesen',
			create_post: 'Einen neuen Entwurf speichern',
			set_post_variants: 'Für jeden Kanal eine Version schreiben',
			upload_media_from_url: 'Medien über einen Link anhängen',
			add_post_to_queue: 'Einen Beitrag in die Warteschlange eines Kanals stellen',
			schedule_post: 'Einen Beitrag für eine feste Zeit planen',
			publish_post_now: 'Einen Beitrag sofort veröffentlichen',
			retry_failed_variants: 'Vom Netzwerk abgelehnte Varianten erneut versuchen',
			reply_to_comment: 'Auf einen Kommentar antworten',
			pause_channel_queue: 'Die Warteschlange eines Kanals pausieren'
		}
	},
	connect: {
		title: 'Wie verbinde ich einen KI-Agenten mit dem PostMovo-MCP-Server?',
		text: 'Einen Prompt einfügen, anmelden und fragen. Das dauert ein paar Minuten.',
		promptTitle: 'Gib deinem Agenten diesen Prompt',
		promptText: 'Derselbe Prompt für jeden Agenten. Er enthält nichts Geheimes.',
		promptLabel: 'Einrichtungs-Prompt',
		linkText: 'Dein Client fragt nur nach einer Adresse? Füge diesen Link ein.',
		linkLabel: 'PostMovo-MCP-Link',
		signInTitle: 'Anmelden und Zugriff erlauben',
		signInText:
			'Dein Client öffnet im Browser die Anmeldung von PostMovo. Wähle den Workspace, klicke auf „Zugriff erlauben“ und bitte dann: „Liste meine verbundenen Kanäle auf“, um die Verbindung zu prüfen.',
		points: [
			'Kein API-Schlüssel zu kopieren',
			'Ein Workspace oder alle',
			'Jederzeit in PostMovo widerrufbar'
		],
		steps: [
			'Kopiere den Einrichtungs-Prompt.',
			'Füge ihn in deinen Agenten ein. Er fügt den Server hinzu oder zeigt dir, wo du klicken musst.',
			'Melde dich bei PostMovo an, wenn der Client dich fragt, und erlaube den Zugriff.',
			'Bitte deinen Agenten zu posten. Fang mit Entwürfen an.'
		],
		setUp: '{name} einrichten',
		taglines: {
			claude: 'Plane Beiträge, indem du Claude im Web, am Desktop oder am Handy fragst.',
			chatgpt: 'Entwirf, plane und veröffentliche direkt aus einem ChatGPT-Chat.',
			cursor: 'Kündige an, was du gerade ausgeliefert hast, direkt aus deinem Editor.'
		}
	},
	clients: {
		title: 'Installation nach Client',
		text: 'Die meisten Clients nutzen denselben Link. Jede Anleitung nennt die genauen Schritte und was hilft, wenn die Verbindung nicht klappt.',
		client: 'Client',
		where: 'Wo du ihn hinzufügst',
		setup: 'Einrichtung',
		guide: 'Anleitung für {name}',
		guidesTitle: 'Einrichtung nach Agent',
		surfaces: {
			chatgpt: 'Eigener Connector in ChatGPT',
			claude: 'Eigener Connector für Web, Desktop und Handy',
			codex: 'Remote-MCP in config.toml',
			'claude-code': 'Ein Befehl im Terminal',
			cursor: 'mcp.json in Cursor',
			'gemini-cli': 'settings.json in Gemini CLI',
			'github-copilot': 'MCP-Server in VS Code',
			'vs-code': 'MCP: Add Server',
			grok: 'Eigener Connector oder Grok Build CLI',
			'grok-bot': 'Skill für die HTTP-API',
			openclaw: 'openclaw mcp',
			hermes: 'MCP-Server mit OAuth',
			opencode: 'opencode.json',
			perplexity: 'Remote-Connector',
			devin: 'MCP Marketplace',
			antigravity: 'Lokale Bridge'
		}
	},
	cli: {
		title: 'Dein Agent unterstützt kein MCP?',
		text: 'Jeder Agent, der Shell-Befehle ausführt, kann die PostMovo-CLI nutzen. Jeder Befehl kann JSON ausgeben, sodass der Agent Ergebnisse liest, statt zu raten. Bots und deine eigenen Apps können die API nutzen.',
		cliDocs: 'CLI-Doku',
		apiDocs: 'API-Doku',
		agents: 'Alle KI-Agenten'
	},
	orbit: {
		title: 'Ein MCP-Link für alle deine Kanäle',
		text: 'Verbinde deine Konten einmal in PostMovo. Danach kann jeder MCP-Client dort posten, und PostMovo veröffentlicht zur festgelegten Zeit.'
	},
	security: {
		title: 'Ist der PostMovo-MCP-Server sicher?',
		text: 'Deine KI arbeitet in deinem PostMovo-Konto, mit dem Zugriff, den du erlaubst.',
		oauth: {
			title: 'Anmeldung über OAuth, kein API-Schlüssel',
			text: 'Dein Client öffnet im Browser die Anmeldung von PostMovo. Kein Schlüssel und kein Passwort landet in einem Chat.'
		},
		access: {
			title: 'Nur lesen oder voller Zugriff',
			text: 'Dein Client fragt mcp:read an, um Pläne und Ergebnisse anzusehen, oder mcp:full, um Beiträge zu erstellen, zu planen und zu veröffentlichen. Die Anmeldeseite zeigt, was davon.'
		},
		channels: {
			title: 'Nur deine verbundenen Kanäle',
			text: 'Deine KI erreicht nur die Kanäle, die in deinem PostMovo-Workspace verbunden sind, und hält sich an die Regeln jedes Netzwerks.'
		},
		revoke: {
			title: 'Jederzeit widerrufbar',
			text: 'Entzieh einem Client den Zugriff in PostMovo, wann immer du willst. Entwürfe bleiben zur Prüfung im Kalender.'
		}
	},
	chats: {
		title: 'Worum kannst du deine KI bitten?',
		text: 'Um alles, worum du jemanden im Team bitten würdest, der eure Social-Media-Konten betreut. Hier ein paar Beispielchats.',
		claude: {
			prompt:
				'Liste meine verbundenen Kanäle auf und entwirf für jeden einen Beitrag über unsere neue Funktion.',
			reply:
				'YouTube, TikTok und Instagram sind verbunden. Ich habe drei Entwürfe gespeichert, einen pro Kanal. Schau sie dir bitte an.',
			done: 'Als Entwürfe in PostMovo gespeichert'
		},
		chatgpt: {
			prompt: 'Plane die drei Videos dieser Woche für YouTube, eins pro Tag um 10 Uhr.',
			reply:
				'Erledigt. Montag, Dienstag und Mittwoch um 10:00 Uhr sind für YouTube eingeplant. Gib die Videos bitte noch in PostMovo frei.',
			done: 'In PostMovo geplant'
		},
		cursor: {
			prompt:
				'Welcher Beitrag der letzten Woche hatte die meisten Aufrufe? Antworte auf neue Kommentare dazu.',
			reply:
				'Dein Launch-Video hatte die meisten Aufrufe. Ich habe auf die zwei neuen Kommentare geantwortet, die nach dem Preis gefragt haben.',
			done: 'In PostMovo beantwortet'
		}
	},
	platforms: {
		title: 'Auf welchen Plattformen kann meine KI posten?',
		text: 'In allen Netzwerken, die PostMovo unterstützt: insgesamt {count}.',
		availableNow: '(jetzt verfügbar)',
		open: '{live} davon sind heute offen; die anderen kommen dazu, sobald das jeweilige Netzwerk unsere App freigibt.',
		youtube:
			'Bei YouTube wartet jedes Video und jede Antwort auf einen Kommentar, bis du sie in PostMovo freigibst.',
		approval: 'So funktioniert die Freigabe'
	},
	copy: {
		copy: 'Kopieren',
		copied: 'Kopiert',
		aria: '{label} kopieren'
	},
	faq: {
		title: 'Häufige Fragen',
		items: [
			{
				question: 'Was ist ein MCP-Server?',
				answer: [
					'Das Model Context Protocol ist der Standard, mit dem sich KI-Assistenten mit Apps verbinden. Ein MCP-Server stellt die Aktionen einer App als Tools bereit, die der Assistent aufrufen kann. Der Server von PostMovo stellt deine Kanäle, Beiträge, Medien, Kommentare und Zahlen bereit.'
				]
			},
			{
				question: 'Ist der MCP-Link geheim?',
				answer: [
					'Nein. {mcpUrl} ist für alle gleich. Den Zugriff gibt dir die Anmeldung bei deinem PostMovo-Konto, nicht der Link.'
				]
			},
			{
				question: 'Welchen Zugriff bekommt mein Assistent?',
				answer: [
					'Die Anmeldeseite zeigt ihn, bevor du ihn erlaubst: Lesezugriff (mcp:read) für Pläne und Ergebnisse oder vollen Zugriff (mcp:full) zum Erstellen, Planen und Veröffentlichen. Fragt ein Client nach keinem von beiden, bekommt er vollen Zugriff. Trag also mcp:read in seine Konfiguration ein, wenn er nur lesen soll. Du kannst die Verbindung auf einen Workspace beschränken und jederzeit in PostMovo widerrufen.'
				]
			},
			{
				question: 'Kann mein Assistent auf YouTube posten?',
				answer: [
					'Ja. Er schreibt Titel und Beschreibung, fügt das Video hinzu und plant es wie in jedem anderen Netzwerk. Danach bittet dich PostMovo, das Video freizugeben, weil die Regeln von YouTube für jeden Upload dein Einverständnis verlangen, und veröffentlicht es zur geplanten Zeit.',
					'Dasselbe gilt für eine Antwort auf einen Kommentar: Sie wartet, bis du sie in PostMovo abschickst.'
				]
			},
			{
				question: 'Mein Client fragt nach einer OAuth-Client-ID. Was trage ich ein?',
				answer: [
					'Jeder Name geht: Trag zum Beispiel in ChatGPT einfach ChatGPT ein und lass das Secret leer. Claude, Cursor, VS Code und Gemini CLI registrieren sich selbst.'
				]
			},
			{
				question: 'Was kostet das?',
				answer: ['Der MCP-Server kostet nichts extra und ist in jedem Tarif dabei. {pricing}']
			}
		]
	},
	cta: {
		title: 'Überlass Social Media deiner KI',
		text: 'Füge deinem Assistenten den PostMovo-MCP-Link hinzu und poste überall, indem du einfach fragst.',
		primary: 'Loslegen',
		secondary: 'Preise ansehen'
	}
};

export default mcp;
