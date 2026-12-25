import type en from '../en/pages';

// Browser-tab titles, search descriptions and the words for what each channel publishes.
// `{count}`, `{name}`, `{trial}`, `{formats}` (from `formats.*.title`) and `{formatsText}` (from
// `formats.*.text`) are filled in by the page; keep them as they are. Never write "de {name}" or
// "de {formatsText}": both can start with a vowel.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: 'Accueil',
	features: {
		publish: {
			title: 'Calendrier et programmation des réseaux sociaux - PostMovo',
			description:
				'Planifiez votre semaine sur un calendrier en glisser-déposer, avec file d’attente et horaires par canal, et publiez sur chaque réseau depuis un seul endroit.'
		},
		create: {
			title: 'Tableau d’idées de contenu pour réseaux sociaux - PostMovo',
			description:
				'Notez vos idées de publication sur un tableau, étiquetez-les, réutilisez des modèles et transformez les meilleures en une version par canal le moment venu.'
		},
		community: {
			title: 'Boîte de réception sociale pour vos commentaires - PostMovo',
			description:
				'Lisez les commentaires de vos canaux et répondez-y dans une seule boîte de réception, avec des réponses enregistrées : aucune question n’attend des jours.'
		},
		insights: {
			title: 'Statistiques et rapports pour les réseaux sociaux - PostMovo',
			description:
				'Vues, engagement, abonnés et durée de visionnage de vos canaux : triez vos publications pour voir ce qui a marché et exportez un rapport PDF ou Markdown.'
		},
		collaborate: {
			title: 'Collaboration et validation sur les réseaux sociaux - PostMovo',
			description:
				'Invitez votre équipe, choisissez qui rédige et qui valide, et relisez chaque publication avant sa mise en ligne, dans un espace de travail partagé.'
		}
	},
	featuresIndex: {
		title: 'Outil de gestion des réseaux sociaux - PostMovo',
		description:
			'Tout ce que fait PostMovo : calendrier éditorial, tableau d’idées, boîte de commentaires, statistiques et rapports, approbations, agents IA et API.'
	},
	// The page that lists every channel.
	channels: {
		title: 'Publier sur {count} réseaux sociaux à la fois - PostMovo',
		description:
			'Rédigez une publication, adaptez-la à chaque réseau et programmez-la partout d’un coup : YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram, etc.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'Serveur MCP réseaux sociaux pour agents IA - PostMovo',
		description:
			'Avec le serveur MCP de PostMovo, Claude, ChatGPT, Cursor, Codex et tout client MCP programment et publient. Collez une URL, connectez-vous : aucune clé API.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: 'Programmer sur {name} : {formats} - PostMovo',
		titleShort: 'Programmer sur {name}, {trial} jours gratuits - PostMovo',
		description:
			'Programmez vos {formatsText} sur {name} depuis un seul calendrier et laissez votre agent IA les rédiger. {trial} jours gratuits.',
		descriptionWithInsights:
			'Programmez vos {formatsText} sur {name} avec votre agent IA et voyez ce qui marche. {trial} jours gratuits.'
	},
	// What each channel publishes. `title` stands alone as a label or follows a colon in a heading;
	// `text` sits inside a sentence after "vos" ("Programmez vos vidéos et Shorts sur YouTube").
	// Reels, Stories and Shorts keep their capital; Pinterest's own French word is "Épingles";
	// a Discord channel is a "salon", a Telegram channel a "canal".
	formats: {
		facebook: { title: 'Publications, Reels et Stories', text: 'publications, Reels et Stories' },
		instagram: {
			title: 'Publications, Reels, carrousels et Stories',
			text: 'publications, Reels, carrousels et Stories'
		},
		threads: {
			title: 'Publications, threads et carrousels',
			text: 'publications, threads et carrousels'
		},
		linkedin: {
			title: 'Publications, documents et sondages',
			text: 'publications, documents et sondages'
		},
		bluesky: { title: 'Publications, threads et vidéos', text: 'publications, threads et vidéos' },
		x: { title: 'Publications, threads et sondages', text: 'publications, threads et sondages' },
		tiktok: { title: 'Vidéos et carrousels photo', text: 'vidéos et carrousels photo' },
		youtube: { title: 'Vidéos et Shorts', text: 'vidéos et Shorts' },
		googlebusiness: {
			title: 'Nouveautés, offres et événements',
			text: 'nouveautés, offres et événements'
		},
		pinterest: { title: 'Épingles et Épingles vidéo', text: 'Épingles et Épingles vidéo' },
		mastodon: { title: 'Publications et threads', text: 'publications et threads' },
		discord: { title: 'Annonces de salon', text: 'annonces de salon' },
		telegram: { title: 'Publications de canal', text: 'publications de canal' },
		slack: { title: 'Messages de canal', text: 'messages de canal' },
		tumblr: { title: 'Textes, photos et vidéos', text: 'textes, photos et vidéos' },
		wordpress: { title: 'Articles de blog', text: 'articles de blog' },
		devto: { title: 'Articles', text: 'articles' },
		nostr: { title: 'Notes et photos', text: 'notes et photos' },
		twitch: { title: 'Messages de chat', text: 'messages de chat' },
		kick: { title: 'Messages de chat', text: 'messages de chat' },
		dribbble: { title: 'Shots', text: 'Shots' },
		whop: { title: 'Publications de forum', text: 'publications de forum' },
		listmonk: { title: 'Newsletters par e-mail', text: 'newsletters par e-mail' },
		pixelfed: { title: 'Photos et albums', text: 'photos et albums' },
		peertube: { title: 'Vidéos', text: 'vidéos' },
		lemmy: { title: 'Discussions, liens et images', text: 'discussions, liens et images' },
		piefed: { title: 'Discussions, liens et images', text: 'discussions, liens et images' }
	}
};

export default pages;
