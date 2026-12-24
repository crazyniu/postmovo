import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`): keep them as they are. Prices arrive with their currency sign ("$5"), so
// never type a number or a sign next to one. Essentials and Team stay in English; the free plan
// is "l’offre gratuite".
const pricing: typeof en = {
	meta: {
		title: 'Tarifs PostMovo : {free} canaux gratuits, puis {price} par canal',
		description:
			'PostMovo est gratuit jusqu’à {free} canaux. Ensuite, Essentials coûte {essentials} et Team {team} par canal et par mois. La facturation annuelle offre {months} mois.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo est gratuit jusqu’à {free} canaux. Les offres payantes démarrent à {price} par canal et par mois, ou {yearly} en facturation annuelle.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'Des [tarifs] qui suivent vos canaux',
		text: 'Commencez gratuitement avec {free} canaux au maximum. Ensuite, vous payez par canal connecté, et chaque canal supplémentaire coûte moins cher.'
	},
	controls: {
		plans: 'Offres',
		channelCount: 'Nombre de canaux',
		fewer: 'Moins de canaux',
		more: 'Plus de canaux',
		oneChannel: '1 canal',
		channels: '{count} canaux',
		billing: 'Fréquence de facturation',
		monthly: 'Mensuel',
		yearly: 'Annuel',
		save: '{months} mois offerts'
	},
	plans: {
		recommended: 'Recommandé',
		freeSub: 'Jusqu’à {free} canaux',
		perMonth: '/mois',
		billedYearly: '{total} facturés par an',
		billedMonthly: 'facturation mensuelle',
		// Read by screen readers on each card's button: "Commencer avec l’offre Team".
		ctaLabel: '{cta} avec l’offre {plan}',
		note: 'Chaque compte démarre avec l’offre gratuite. Vous pouvez essayer Team gratuitement pendant {trial} jours, sans carte. Passez à une offre payante dans l’application quand il vous faut plus de canaux ou que vous voulez faire venir votre équipe.',
		free: {
			name: 'Gratuit',
			tagline: 'Pour démarrer et essayer tous les canaux qui comptent pour vous.',
			listLabel: 'Inclus :',
			features: [
				'Jusqu’à {free} canaux, hors X',
				'Programmation par calendrier et file d’attente',
				'{posts} publications programmées par canal',
				'1 thread programmé',
				'{ideas} idées, plus étiquettes et modèles',
				'Boîte de réception Communauté',
				'Statistiques',
				'Agents IA via MCP',
				'API REST, CLI et SDK avec 1 clé API',
				'1 utilisateur'
			],
			cta: 'Commencer gratuitement'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'Pour les créateurs et les entreprises qui publient sur davantage de canaux.',
			listLabel: 'Tout ce qu’inclut l’offre gratuite, plus :',
			features: [
				'Autant de canaux que vous en payez',
				'Canaux X',
				'Publications programmées, threads et idées illimités',
				'Groupes de canaux',
				'1 utilisateur',
				'{essentialsKeys} clés API et plus de requêtes API'
			],
			cta: 'Commencer'
		},
		team: {
			name: 'Team',
			tagline: 'Pour les équipes et les agences qui planifient, relisent et publient ensemble.',
			listLabel: 'Tout ce qu’inclut Essentials, plus :',
			features: [
				'Membres d’équipe illimités',
				'Niveaux d’accès',
				'Validation des contenus',
				'Plusieurs espaces de travail',
				'{teamKeys} clés API et le maximum de requêtes API'
			],
			cta: 'Commencer'
		}
	},
	volume: {
		title: 'Chaque canal supplémentaire coûte moins cher',
		text: 'Vos premiers canaux sont facturés au plein tarif. Au-delà de {first} canaux, chaque canal ajouté coûte moins cher : le prix moyen par canal baisse à mesure que vous grandissez. Les tarifs s’entendent par canal et par mois en facturation mensuelle ; la facturation annuelle vous offre {months} mois.',
		channels: 'Canaux',
		each: '{price} par canal'
	},
	compare: {
		title: 'Comparez ce qu’inclut chaque offre',
		lede: 'Les agents IA, l’API, la boîte de réception et les Statistiques sont inclus dans toutes les offres. Les offres payantes ajoutent des canaux, des options de publication et le travail en équipe.',
		feature: 'Fonctionnalité',
		from: '{price} par canal et par mois',
		included: 'Inclus',
		notIncluded: 'Non inclus',
		values: {
			upTo: 'Jusqu’à {free}',
			perChannel: 'Paiement par canal',
			unlimited: 'Illimité',
			several: 'Plusieurs'
		},
		groups: {
			create: {
				name: 'Créer',
				rows: {
					ideas: 'Tableau d’idées',
					tags: 'Étiquettes',
					templates: 'Modèles de publication',
					drafts: 'Brouillons'
				}
			},
			publish: {
				name: 'Publier',
				rows: {
					channels: 'Canaux',
					xChannels: 'Canaux X',
					posts: 'Publications programmées par canal',
					threads: 'Threads programmés',
					calendar: 'Calendrier en glisser-déposer',
					queue: 'Une file d’attente et des horaires de publication par canal',
					versions: 'Une version de chaque publication par canal',
					firstComment: 'Programmation du premier commentaire',
					shortLinks: 'Liens courts avec suivi des clics',
					groups: 'Groupes de canaux',
					media: 'Médiathèque'
				}
			},
			community: {
				name: 'Communauté',
				rows: {
					inbox: 'Réponse aux commentaires dans une seule boîte de réception',
					savedReplies: 'Réponses enregistrées',
					score: 'Score de commentaires'
				}
			},
			insights: {
				name: 'Statistiques',
				rows: {
					insights: 'Statistiques des canaux et des publications',
					reports: 'Rapports PDF et Markdown',
					goal: 'Objectif de publication et série'
				}
			},
			collaborate: {
				name: 'Collaborer',
				rows: {
					users: 'Utilisateurs',
					access: 'Niveaux d’accès',
					approval: 'Validation des contenus',
					workspaces: 'Espaces de travail'
				}
			},
			agents: {
				name: 'Agents IA et développeurs',
				rows: {
					mcp: 'Serveur MCP pour Claude, ChatGPT, Cursor et d’autres',
					api: 'API REST et SDK TypeScript',
					apiKeys: 'Clés API par personne',
					apiRequests: 'Requêtes API par mois pour chacun des 10 premiers canaux',
					cli: 'CLI et nœud n8n',
					webhooks: 'Webhooks'
				}
			},
			support: {
				name: 'Assistance',
				rows: {
					email: 'Assistance par e-mail'
				}
			}
		}
	},
	faq: {
		title: 'Questions fréquentes',
		items: [
			{
				question: 'PostMovo est-il gratuit ?',
				answer: [
					'Oui. L’offre gratuite vous permet de connecter jusqu’à {free} canaux et de programmer des publications sans rien payer. Les offres payantes démarrent à {price} par canal et par mois, ou {yearly} en facturation annuelle.'
				]
			},
			{
				question: 'Y a-t-il un essai gratuit ?',
				answer: [
					'Oui. Chaque compte peut lancer depuis l’application un essai de {trial} jours de l’offre Team, une seule fois et sans carte bancaire. À la fin de l’essai, vous revenez à l’offre gratuite : vos canaux restent connectés, et ceux au-delà des {free} premiers sont verrouillés jusqu’à ce que vous passiez à une offre payante.'
				]
			},
			{
				question: 'Qu’est-ce qui compte comme un canal ?',
				answer: [
					'Chaque compte sur lequel vous publiez : une chaîne YouTube, un compte TikTok, une Page Facebook. Trois chaînes YouTube comptent pour trois.'
				]
			},
			{
				question: 'Comment le prix évolue-t-il avec le nombre de canaux ?',
				answer: [
					'Les {first} premiers canaux sont facturés au plein tarif, et chaque canal suivant coûte moins cher. Le tableau de cette page indique le tarif de chaque tranche de canaux.'
				]
			},
			{
				question: 'Vaut-il mieux payer au mois ou à l’année ?',
				answer: [
					'Les deux sont possibles. En facturation annuelle, vous payez {paid} mois pour une année complète : un canal Essentials revient alors à {yearly} par mois au lieu de {price}.'
				]
			},
			{
				question: 'Quelle est la différence entre Essentials et Team ?',
				answer: [
					'Essentials s’adresse à une seule personne. Team ajoute un nombre illimité de membres, des niveaux d’accès, la validation des contenus et plusieurs espaces de travail.'
				]
			},
			{
				question: 'Puis-je ajouter ou retirer des canaux plus tard ?',
				answer: [
					'Oui. Ajoutez ou retirez des canaux de votre offre quand vous le souhaitez : le prix suit leur nombre.'
				]
			},
			{
				question: 'Les agents IA sont-ils inclus ?',
				answer: [
					'Oui, dans toutes les offres, y compris la gratuite. Le serveur MCP, la CLI et l’API ne sont pas facturés à part : Claude, ChatGPT ou n’importe quel agent peut donc programmer pour vous.'
				]
			},
			{
				question: 'Qui s’occupe des taxes de vente et de la TVA ?',
				answer: [
					'Les paiements sont gérés par notre revendeur, qui se charge aussi des taxes de vente et de la TVA. Vous pouvez résilier à tout moment depuis les Paramètres.'
				]
			},
			{
				question: 'Proposez-vous des remboursements ?',
				answer: ['Oui. La politique de remboursement ci-dessous explique quand et comment.']
			}
		]
	},
	refund: 'Lire la politique de remboursement'
};

export default pricing;
