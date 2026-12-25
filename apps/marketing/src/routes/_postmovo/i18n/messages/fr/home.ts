import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are.
const home: typeof en = {
	meta: {
		title: 'Planification réseaux sociaux, {trial} jours gratuits - PostMovo',
		description:
			'Programmez publications et vidéos sur {count} réseaux sociaux depuis un seul calendrier, à la main ou via ChatGPT et Claude. Gratuit les {trial} premiers jours.'
	},
	hero: {
		title: 'Programmez et publiez sur vos réseaux sociaux [depuis un seul endroit]',
		sub: 'Rédigez une publication une seule fois, mettez-la en file d’attente pour {count} réseaux, répondez aux commentaires et voyez ce qui fonctionne. Faites-le vous-même, ou confiez-le à ChatGPT ou Claude.',
		cta: 'Commencer gratuitement',
		note: 'Gratuit les {trial} premiers jours',
		channelsLabel: 'Canaux pris en charge'
	},
	film: {
		watch: 'Voir la vidéo',
		title: 'PostMovo en {seconds} secondes',
		description:
			'Une courte vidéo sans voix : rédigez une publication une seule fois, adaptez-la à chaque réseau, gérez-les tous sur un calendrier, laissez un assistant IA planifier vos vidéos et répondre aux commentaires, faites de même depuis votre téléphone, voyez ce qui a fonctionné et hébergez le tout sur votre propre serveur.'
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
			label: 'Boîte de réception',
			title: 'Répondez aux commentaires au même endroit',
			text: 'Lisez les commentaires de vos canaux et répondez-y dans une seule liste, avec des réponses enregistrées pour les questions qui reviennent chaque semaine.'
		},
		insights: {
			label: 'Analyses',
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
			'Programme les trois Shorts de cette semaine sur YouTube, TikTok et Instagram, un par jour à 18 h.',
		chatReply:
			'C’est fait. J’ai trouvé vos trois vidéos, rédigé une légende pour chaque réseau et tout programmé pour lundi, mercredi et vendredi à 18 h. Il vous reste à valider celles pour YouTube dans PostMovo.',
		chatDone: 'Programmé dans PostMovo',
		chatApp: {
			using: 'Utilise PostMovo',
			newChat: 'Nouveau chat',
			search: 'Rechercher',
			library: 'Bibliothèque',
			ask: 'Posez une question'
		}
	},
	youtube: {
		title: 'Vous validez chaque vidéo et chaque réponse sur YouTube',
		text: 'PostMovo utilise YouTube API Services pour publier vos vidéos et afficher leurs commentaires et leurs chiffres. Rien ne part sur YouTube sans votre accord.',
		approve: {
			title: 'Vous vérifiez chaque vidéo',
			text: 'Vous vous connectez à PostMovo, vérifiez la vidéo, son titre et ses réglages, puis la programmez ou la publiez vous-même. Vous envoyez aussi vous-même chaque réponse à un commentaire.'
		},
		assistants: {
			title: 'Les assistants IA et les applications demandent d’abord',
			text: 'Ce que ChatGPT, Claude, l’API, la CLI ou n8n programment pour YouTube attend votre validation dans PostMovo. Si la vidéo, le texte ou les réglages changent, elle vous est redemandée.'
		},
		data: {
			title: 'Vous décidez qui voit vos données',
			text: 'Un assistant ou une application ne voit votre chaîne YouTube, vos commentaires et vos chiffres que si vous autorisez la connexion, et seulement dans les espaces de travail que vous choisissez. Vous pouvez retirer cet accès à tout moment.'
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
		trial: 'jours gratuits pour essayer',
		price: 'par mois pour {essentialsChannels} canaux, ou {yearly} par an'
	},
	cta: {
		title: 'Publiez sur vos réseaux sociaux [à l’heure prévue]',
		note: 'Gratuit les {trial} premiers jours. L’inscription ne demande pas de carte.'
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
					'Sur YouTube, chaque vidéo et chaque réponse à un commentaire attend votre validation dans PostMovo.'
				]
			},
			{
				question: 'PostMovo propose-t-il une API et des webhooks ?',
				answer: [
					'Oui. Chaque compte inclut l’API REST pour les publications, les médias et les canaux, des webhooks pour les événements liés aux publications et aux canaux, un SDK TypeScript, une CLI et un nœud n8n.',
					'Les vidéos et les réponses YouTube envoyées par l’API attendent votre validation dans PostMovo.'
				]
			},
			{
				question: 'Quelles statistiques PostMovo affiche-t-il ?',
				answer: [
					'La section Analyses affiche les vues, l’engagement, les abonnés et plus encore pour chaque publication et chaque canal, à partir de l’API officielle de chaque réseau. Vous pouvez exporter un rapport PDF ou partager un résumé sous forme de publication.'
				]
			},
			{
				question: 'Puis-je travailler en équipe ?',
				answer: [
					'Oui. Les offres Team et Agency incluent un nombre illimité de membres, des niveaux d’accès et la validation des contenus : une publication peut ainsi attendre sa relecture avant d’être mise en ligne.'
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
