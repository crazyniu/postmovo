import type en from '../en/home';

// Home page texts. `{count}`, `{free}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are.
const home: typeof en = {
	meta: {
		title: 'Outil gratuit de planification réseaux sociaux - PostMovo',
		description:
			'Programmez publications et vidéos sur {count} réseaux sociaux depuis un seul calendrier, à la main ou via ChatGPT et Claude. Gratuit jusqu’à {free} canaux.'
	},
	hero: {
		title: 'Programmez et publiez sur vos réseaux sociaux [depuis un seul endroit]',
		sub: 'Rédigez une publication une seule fois, mettez-la en file d’attente pour {count} réseaux, répondez aux commentaires et voyez ce qui fonctionne. Faites-le vous-même, ou confiez-le à ChatGPT ou Claude.',
		cta: 'Commencer gratuitement',
		note: 'Gratuit jusqu’à {free} canaux',
		channelsLabel: 'Canaux pris en charge'
	},
	film: {
		watch: 'Voir la vidéo',
		title: 'PostMovo en {seconds} secondes',
		description:
			'Une courte vidéo sans voix : rédigez une publication une seule fois, adaptez-la à chaque réseau, planifiez la semaine sur un calendrier, demandez à un assistant IA, répondez aux commentaires et voyez ce qui a fonctionné.'
	},
	core: {
		heading: 'Fonctionnalités clés',
		learnMore: 'En savoir plus',
		publish: {
			label: 'Publier',
			title: 'Planifiez la semaine et publiez à l’heure prévue',
			text: 'Retrouvez toutes vos publications sur un seul calendrier. Donnez à chaque canal sa file d’attente et ses horaires de publication : PostMovo publie à l’heure.'
		},
		create: {
			label: 'Créer',
			title: 'Gardez chaque idée et transformez les meilleures en publications',
			text: 'Notez vos idées dès qu’elles vous viennent, classez-les avec des étiquettes et transformez-les en publications le moment venu.'
		},
		community: {
			label: 'Communauté',
			title: 'Répondez aux commentaires au même endroit',
			text: 'Lisez les commentaires de vos canaux et répondez-y dans une seule liste, avec des réponses enregistrées pour les questions qui reviennent chaque semaine.'
		},
		insights: {
			label: 'Statistiques',
			title: 'Voyez ce qui fonctionne',
			text: 'Suivez les résultats de vos canaux et de vos publications, repérez ce qui a marché et exportez un rapport quand vous en avez besoin.'
		}
	},
	more: {
		heading: 'Et aussi',
		collaborate: {
			title: 'Collaborer',
			text: 'Réunissez votre équipe dans un même espace de travail, avec des rôles, et laissez les publications en attente de validation avant leur mise en ligne.'
		},
		agents: {
			title: 'Assistants IA',
			text: 'Connectez ChatGPT, Claude, Cursor et d’autres assistants. Ils rédigent et programment des publications dans votre espace de travail.'
		},
		api: {
			title: 'API et automatisation',
			text: 'Une API REST, des webhooks, un SDK TypeScript, une CLI et un nœud n8n pour tout ce que vous voulez automatiser.'
		}
	},
	channels: {
		title: 'Connectez vos canaux'
	},
	assistant: {
		eyebrow: 'MCP · API · Agents',
		title: 'Planifiez et publiez [depuis votre assistant IA]',
		text: 'Connectez PostMovo à ChatGPT ou Claude et gérez vos publications par simple conversation. Au moment de la connexion, vous autorisez un espace de travail ou tous.',
		askLabel: 'Demandez :',
		ask: '« Quelles ont été mes meilleures publications ce mois-ci ? » Votre assistant lit les chiffres dans PostMovo.',
		planLabel: 'Planifiez :',
		plan: 'Transformez ce qui a marché en publications pour la semaine prochaine.',
		postLabel: 'Publiez :',
		post: 'Les publications arrivent dans votre file d’attente, aux horaires que vous avez définis.',
		learnMore: 'En savoir plus',
		docs: 'Lire la documentation',
		chatPrompt:
			'Programme les trois vidéos de cette semaine sur TikTok, Instagram et Facebook, une par jour à 18 h.',
		chatReply:
			'C’est fait. J’ai trouvé vos trois vidéos, rédigé une légende pour chaque réseau et tout programmé pour lundi, mercredi et vendredi à 18 h.',
		chatDone: 'Programmé dans PostMovo'
	},
	youtube: {
		title: 'Chaque mise en ligne sur YouTube attend votre validation',
		text: 'PostMovo utilise YouTube API Services pour publier vos vidéos et afficher leurs commentaires et leurs chiffres. Une vidéo ne part que lorsque vous le décidez.',
		approve: {
			title: 'Vous validez chaque vidéo',
			text: 'Vous vous connectez à PostMovo, vérifiez la publication, puis la programmez ou la publiez. Sans cette étape, rien ne part sur YouTube.'
		},
		drafts: {
			title: 'Les assistants IA et les applications préparent seulement des brouillons',
			text: 'ChatGPT, Claude, les clés API, la CLI, n8n et les autres applications connectées ne peuvent ni mettre en ligne ni programmer une vidéo YouTube, ni répondre à un commentaire YouTube.'
		},
		data: {
			title: 'Vos données YouTube restent dans PostMovo',
			text: 'Seuls vous et votre équipe voyez les informations de la chaîne, les liens des vidéos, les commentaires et les chiffres de YouTube. Les applications connectées ne les reçoivent jamais.'
		},
		privacy: 'Lire la politique de confidentialité',
		docs: 'Comment fonctionne la validation'
	},
	resources: {
		eyebrow: 'Ressources',
		title: 'Apprendre, créer et obtenir de l’aide',
		text: 'Des guides pour mieux publier, une documentation pour créer avec PostMovo et de l’aide quand il vous en faut.'
	},
	facts: {
		eyebrow: 'Sans surprise',
		title: 'Les chiffres, d’entrée de jeu',
		text: 'Ce que PostMovo couvre et ce qu’il coûte, avant de vous inscrire.',
		button: 'Voir les tarifs',
		networks: 'réseaux sociaux où publier',
		assistants: 'assistants et agents IA à connecter',
		free: 'canaux dans l’offre gratuite',
		price: 'par canal et par mois, ou {yearly} en facturation annuelle'
	},
	cta: {
		title: 'Publiez sur vos réseaux sociaux [à l’heure prévue]',
		note: 'Sans carte bancaire. Gratuit jusqu’à {free} canaux.'
	},
	faq: {
		title: 'Questions fréquentes',
		items: [
			{
				question: 'Qu’est-ce que PostMovo ?',
				answer: [
					'PostMovo est un outil de programmation pour les réseaux sociaux. Vous rédigez une publication une seule fois, vous choisissez les canaux, et il publie sur chacun à l’heure prévue. Commentaires et résultats reviennent au même endroit.',
					'Vous pouvez aussi laisser un assistant IA comme ChatGPT ou Claude planifier, rédiger et programmer vos publications. Tout arrive sur un seul calendrier.'
				]
			},
			{
				question: 'Quels réseaux sociaux PostMovo prend-il en charge ?',
				answer: [
					'PostMovo publie sur {channels}.',
					'Vous pouvez en connecter {live} dès aujourd’hui, dont YouTube, Discord, Bluesky, Mastodon, Tumblr et WordPress. Les autres ouvriront à mesure que chaque réseau approuvera notre application.'
				]
			},
			{
				question: 'Puis-je publier le même contenu sur plusieurs réseaux à la fois ?',
				answer: [
					'Oui. Rédigez une publication une seule fois, choisissez les canaux, et PostMovo en crée une version pour chacun : vous pouvez ainsi modifier la légende, les médias ou les paramètres réseau par réseau avant la mise en ligne.'
				]
			},
			{
				question: 'Des assistants IA comme ChatGPT ou Claude peuvent-ils publier via PostMovo ?',
				answer: [
					'Oui. Ajoutez une seule URL MCP ({mcpUrl}) à votre assistant, connectez-vous à PostMovo et autorisez un espace de travail ou tous. L’assistant peut alors lister vos canaux, rédiger des publications, les programmer et vous rendre compte des résultats.',
					'YouTube fait exception. L’assistant prépare seulement un brouillon, et vous validez chaque mise en ligne dans PostMovo. Il ne voit ni vos commentaires, ni vos chiffres, ni les informations de votre chaîne YouTube.'
				]
			},
			{
				question: 'PostMovo propose-t-il une API et des webhooks ?',
				answer: [
					'Oui. Chaque compte inclut l’API REST pour les publications, les médias et les canaux, des webhooks pour les événements liés aux publications et aux canaux, un SDK TypeScript, une CLI et un nœud n8n.',
					'Pour YouTube, l’API prépare seulement des brouillons, et vous validez chaque mise en ligne dans PostMovo.'
				]
			},
			{
				question: 'Quelles statistiques PostMovo affiche-t-il ?',
				answer: [
					'La section Statistiques affiche les vues, l’engagement, les abonnés et plus encore pour chaque publication et chaque canal, à partir de l’API officielle de chaque réseau. Vous pouvez exporter un rapport PDF ou partager un résumé sous forme de publication.'
				]
			},
			{
				question: 'Puis-je travailler en équipe ?',
				answer: [
					'Oui. L’offre Team inclut un nombre illimité de membres, des niveaux d’accès et la validation des contenus : une publication peut ainsi attendre sa relecture avant d’être mise en ligne.'
				]
			},
			{
				question: 'Combien coûte PostMovo ?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
