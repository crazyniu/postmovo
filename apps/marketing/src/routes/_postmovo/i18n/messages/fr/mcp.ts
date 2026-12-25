import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'Serveur MCP de PostMovo',
		title: 'Serveur MCP pour réseaux sociaux, conçu pour les agents IA',
		bullets: [
			'Compatible avec Claude, ChatGPT, Cursor, Codex et tout client MCP',
			'Programmez et publiez sur {count} réseaux, sur simple demande',
			'Un prompt et une connexion dans le navigateur. Aucune clé API'
		],
		cta: 'Commencer',
		docs: 'Lire la documentation',
		note: 'PostMovo MCP permet aux agents IA d’utiliser votre compte PostMovo via le Model Context Protocol. Veillez à ce qu’une personne garde toujours le contrôle. Consultez tous les [guides par agent IA].'
	},
	what: {
		title: 'Qu’est-ce qu’un serveur MCP pour les réseaux sociaux ?',
		text: 'Un serveur MCP pour les réseaux sociaux permet à un assistant IA de publier à votre place. Celui de PostMovo met vos canaux, publications, médias, commentaires et chiffres à disposition sous forme d’outils : Claude, ChatGPT ou Cursor peuvent ainsi rédiger, programmer et publier à votre demande.',
		ask: {
			title: 'Demandez, avec vos mots',
			text: 'Dites à votre IA quoi publier et quand. Elle rédige, programme et publie pour vous.'
		},
		networks: {
			title: '{count} réseaux à la fois',
			text: 'Publiez sur YouTube, TikTok, Instagram, LinkedIn, X et d’autres depuis une seule conversation.'
		},
		connect: {
			title: 'Un prompt, une seule connexion',
			text: 'Rien à installer. Donnez un prompt à ChatGPT, Claude, Cursor ou Codex, puis connectez-vous.'
		},
		schedule: {
			title: 'Programmez à l’avance',
			text: 'Demandez à votre IA de planifier une semaine de contenu et de choisir les horaires. PostMovo publie à l’heure prévue.'
		},
		results: {
			title: 'Résultats et commentaires',
			text: 'Votre IA peut lire les chiffres de vos publications et les commentaires de votre boîte de réception, puis y répondre.'
		},
		account: {
			title: 'Tout reste dans votre compte',
			text: 'La connexion passe par votre propre compte PostMovo, pour un espace de travail ou pour tous.'
		}
	},
	tools: {
		title: 'Que peut faire PostMovo MCP ?',
		text: 'Voici les outils dont dispose votre IA. L’accès en lecture seule permet de consulter ; l’accès complet ajoute les outils qui modifient des publications ou envoient quelque chose à un réseau.',
		tool: 'Outil',
		does: 'Ce qu’il fait',
		readOnly: 'Lecture seule',
		full: 'Accès complet',
		yes: 'Oui',
		no: 'Non',
		reference: 'Toutes les descriptions sont dans la [référence des outils].',
		list: {
			list_workspaces: 'Lister les espaces de travail que vous pouvez utiliser',
			list_accounts: 'Lister vos canaux connectés',
			list_posts: 'Trouver des publications par statut ou par date',
			get_post: 'Lire une publication et ses variantes',
			validate_post: 'Vérifier une publication selon les règles de chaque réseau',
			suggest_next_slot: 'Trouver le prochain créneau libre',
			get_post_metrics: 'Lire les chiffres d’une publication',
			list_inbox: 'Lire les commentaires de votre boîte de réception',
			create_post: 'Enregistrer un nouveau brouillon',
			set_post_variants: 'Rédiger une version pour chaque canal',
			upload_media_from_url: 'Joindre un média à partir d’un lien',
			add_post_to_queue: 'Ajouter une publication à la file d’attente d’un canal',
			schedule_post: 'Programmer une publication à une heure précise',
			publish_post_now: 'Publier tout de suite',
			retry_failed_variants: 'Réessayer les variantes refusées par un réseau',
			reply_to_comment: 'Répondre à un commentaire',
			pause_channel_queue: 'Mettre en pause la file d’attente d’un canal'
		}
	},
	connect: {
		title: 'Comment connecter un agent IA au serveur MCP de PostMovo ?',
		text: 'Collez un prompt, connectez-vous et demandez. Cela prend quelques minutes.',
		promptTitle: 'Donnez ce prompt à votre agent',
		promptText: 'Le même prompt pour tous les agents. Il ne contient aucun secret.',
		promptLabel: 'Prompt de configuration',
		linkText: 'Votre client demande seulement une adresse ? Collez ce lien.',
		linkLabel: 'Lien MCP de PostMovo',
		signInTitle: 'Connectez-vous et autorisez l’accès',
		signInText:
			'Votre client ouvre la connexion à PostMovo dans le navigateur. Choisissez l’espace de travail, cliquez sur « Autoriser l’accès », puis demandez « liste mes canaux connectés » pour vérifier la connexion.',
		points: [
			'Aucune clé API à copier',
			'Un espace de travail ou tous',
			'Révocable à tout moment depuis PostMovo'
		],
		steps: [
			'Copiez le prompt de configuration.',
			'Collez-le dans votre agent. Il ajoute le serveur ou vous montre où cliquer.',
			'Connectez-vous à PostMovo quand le client le demande et autorisez l’accès.',
			'Demandez à votre agent de publier. Commencez par des brouillons.'
		],
		setUp: 'Configurer {name}',
		taglines: {
			claude:
				'Planifiez et programmez vos publications en le demandant à Claude, sur le web, l’ordinateur ou le téléphone.',
			chatgpt: 'Rédigez, programmez et publiez depuis une conversation ChatGPT.',
			cursor: 'Annoncez ce que vous venez de livrer depuis l’éditeur où vous l’avez codé.'
		}
	},
	clients: {
		title: 'Installation par client',
		text: 'La plupart des clients utilisent le même lien. Chaque guide donne les étapes exactes et la marche à suivre si la connexion échoue.',
		client: 'Client',
		where: 'Où l’ajouter',
		setup: 'Configuration',
		guide: 'Guide {name}',
		guidesTitle: 'Guides de configuration par agent',
		surfaces: {
			chatgpt: 'Connecteur personnalisé dans ChatGPT',
			claude: 'Connecteur personnalisé pour web, ordinateur et téléphone',
			codex: 'MCP distant dans config.toml',
			'claude-code': 'Une commande dans le terminal',
			cursor: 'mcp.json dans Cursor',
			'gemini-cli': 'settings.json dans Gemini CLI',
			'github-copilot': 'Serveur MCP dans VS Code',
			'vs-code': 'MCP: Add Server',
			grok: 'Connecteur personnalisé ou Grok Build CLI',
			'grok-bot': 'Skill pour l’API HTTP',
			openclaw: 'openclaw mcp',
			hermes: 'Serveur MCP avec OAuth',
			opencode: 'opencode.json',
			perplexity: 'Connecteur distant',
			devin: 'MCP Marketplace',
			antigravity: 'Passerelle locale'
		}
	},
	cli: {
		title: 'Votre agent ne prend pas en charge MCP ?',
		text: 'Tout agent capable d’exécuter des commandes shell peut utiliser la CLI de PostMovo. Chaque commande peut renvoyer du JSON : l’agent lit les résultats au lieu de deviner. Les bots et vos propres applications peuvent utiliser l’API.',
		cliDocs: 'Documentation de la CLI',
		apiDocs: 'Documentation de l’API',
		agents: 'Tous les agents IA'
	},
	orbit: {
		title: 'Un seul lien MCP pour tous vos canaux',
		text: 'Connectez vos comptes une fois dans PostMovo. N’importe quel client MCP peut ensuite y publier, et PostMovo met en ligne à l’heure que vous avez fixée.'
	},
	security: {
		title: 'Le serveur MCP de PostMovo est-il sécurisé ?',
		text: 'Votre IA travaille dans votre compte PostMovo, avec l’accès que vous approuvez.',
		oauth: {
			title: 'Connexion OAuth, sans clé API',
			text: 'Votre client ouvre la connexion à PostMovo dans le navigateur. Aucune clé ni aucun mot de passe n’est collé dans une conversation.'
		},
		access: {
			title: 'Lecture seule ou accès complet',
			text: 'Votre client demande mcp:read pour consulter les programmations et les résultats, ou mcp:full pour créer, programmer et publier. La page de connexion indique lequel.'
		},
		channels: {
			title: 'Uniquement vos canaux connectés',
			text: 'Votre IA n’atteint que les canaux connectés dans votre espace de travail PostMovo, dans le respect des règles de chaque réseau.'
		},
		revoke: {
			title: 'Révocable à tout moment',
			text: 'Retirez l’accès d’un client depuis PostMovo quand vous le souhaitez. Les brouillons restent dans votre calendrier pour relecture.'
		}
	},
	chats: {
		title: 'Que pouvez-vous demander à votre IA ?',
		text: 'Tout ce que vous demanderiez à la personne qui gère vos réseaux sociaux. Voici quelques exemples de conversations.',
		claude: {
			prompt:
				'Liste mes canaux connectés, puis rédige pour chacun un brouillon qui annonce notre nouvelle fonctionnalité.',
			reply:
				'YouTube, TikTok et Instagram sont connectés. J’ai enregistré trois brouillons, un par canal, pour relecture.',
			done: 'Enregistré comme brouillons dans PostMovo'
		},
		chatgpt: {
			prompt: 'Programme les trois vidéos de la semaine sur YouTube, une par jour à 10 h.',
			reply:
				'C’est fait. Lundi, mardi et mercredi à 10:00 sont réservés sur YouTube. Pensez à approuver les vidéos dans PostMovo.',
			done: 'Programmé dans PostMovo'
		},
		cursor: {
			prompt:
				'Quelle publication de la semaine dernière a fait le plus de vues ? Réponds à ses nouveaux commentaires.',
			reply:
				'Votre vidéo de lancement arrive en tête des vues. J’ai répondu aux deux nouveaux commentaires qui demandaient le prix.',
			done: 'Réponses envoyées dans PostMovo'
		}
	},
	platforms: {
		title: 'Sur quelles plateformes mon IA peut-elle publier ?',
		text: 'Tous les réseaux pris en charge par PostMovo, soit {count} au total.',
		availableNow: '(disponible maintenant)',
		open: '{live} d’entre eux sont ouverts aujourd’hui ; les autres ouvrent dès que chaque réseau approuve notre application.',
		youtube:
			'Sur YouTube, chaque vidéo et chaque réponse à un commentaire attend votre approbation dans PostMovo.',
		approval: 'Comment fonctionne l’approbation'
	},
	copy: {
		copy: 'Copier',
		copied: 'Copié',
		aria: 'Copier : {label}'
	},
	faq: {
		title: 'Questions fréquentes',
		items: [
			{
				question: 'Qu’est-ce qu’un serveur MCP ?',
				answer: [
					'Le Model Context Protocol est le moyen standard de connecter les assistants IA aux applications. Un serveur MCP présente les actions d’une application comme des outils que l’assistant peut appeler. Celui de PostMovo donne accès à vos canaux, publications, médias, commentaires et chiffres.'
				]
			},
			{
				question: 'Le lien MCP est-il secret ?',
				answer: [
					'Non. {mcpUrl} est le même pour tout le monde. L’accès vient de la connexion à votre compte PostMovo, pas du lien.'
				]
			},
			{
				question: 'Quel accès mon assistant obtient-il ?',
				answer: [
					'La page de connexion l’indique avant que vous l’autorisiez : lecture seule (mcp:read) pour consulter les programmations et les résultats, ou accès complet (mcp:full) pour créer, programmer et publier. Un client qui ne précise rien obtient l’accès complet : indiquez mcp:read dans sa configuration s’il doit seulement consulter. Vous pouvez limiter la connexion à un espace de travail et la révoquer à tout moment depuis PostMovo.'
				]
			},
			{
				question: 'Mon assistant peut-il publier sur YouTube ?',
				answer: [
					'Oui. Il rédige le titre et la description, ajoute la vidéo et la programme comme sur tous les autres réseaux. PostMovo vous demande ensuite d’approuver la vidéo, car les règles de YouTube exigent votre accord pour chaque mise en ligne, puis la publie à l’heure prévue.',
					'Il en va de même pour une réponse à un commentaire : elle attend que vous l’envoyiez dans PostMovo.'
				]
			},
			{
				question: 'Mon client demande un identifiant client OAuth. Que dois-je saisir ?',
				answer: [
					'N’importe quel nom convient : saisissez par exemple ChatGPT dans ChatGPT et laissez le secret vide. Claude, Cursor, VS Code et Gemini CLI s’enregistrent tout seuls.'
				]
			},
			{
				question: 'Combien ça coûte ?',
				answer: [
					'Le serveur MCP n’est pas facturé à part et fonctionne avec toutes les offres. {pricing}'
				]
			}
		]
	},
	cta: {
		title: 'Confiez vos réseaux sociaux à votre IA',
		text: 'Ajoutez le lien MCP de PostMovo à votre assistant et publiez partout, sur simple demande.',
		primary: 'Commencer',
		secondary: 'Voir les tarifs'
	}
};

export default mcp;
