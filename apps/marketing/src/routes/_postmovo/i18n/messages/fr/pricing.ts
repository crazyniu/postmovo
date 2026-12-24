import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'Tarifs PostMovo : dès {price} par mois pour {essentialsChannels} canaux',
		description:
			'Essentials coûte {essentials} par mois pour {essentialsChannels} canaux, Team {team} pour {teamChannels}, Agency {agency} pour {agencyChannels}. Les {trial} premiers jours sont gratuits, et le paiement annuel offre {months} mois.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'Les offres démarrent à {price} par mois, ou {yearly} par an, pour {essentialsChannels} canaux. Les {trial} premiers jours de chaque offre sont gratuits.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'Un [prix fixe] pour tous vos canaux',
		text: 'Choisissez l’offre qui a assez de canaux. Tous les réseaux, la file d’attente et les agents IA sont dans chacune, et les {trial} premiers jours sont gratuits.'
	},
	controls: {
		plans: 'Offres',
		channels: '{count} canaux',
		billing: 'Fréquence de facturation',
		monthly: 'Mensuel',
		yearly: 'Annuel',
		save: '{months} mois offerts'
	},
	plans: {
		recommended: 'Recommandé',
		perMonth: '/mois',
		billedYearly: '{total} facturés par an',
		billedMonthly: 'facturation mensuelle',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} avec l’offre {plan}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'Les offres payantes ouvrent bientôt. D’ici là, un nouveau compte est gratuit pour {free} canaux et peut essayer Team pendant {trial} jours sans carte.',
		note: 'L’inscription, la connexion des canaux et la rédaction sont gratuites, sans carte. Vous choisissez une offre quand votre première publication part.',
		essentials: {
			name: 'Essentials',
			tagline: 'Pour une personne qui publie sur quelques canaux.',
			listLabel: 'Inclus :',
			features: [
				'{essentialsChannels} canaux',
				'Tous les réseaux, X compris',
				'Publications et threads programmés illimités',
				'{essentialsPosts} publications par mois sur X',
				'Idées illimitées',
				'Statistiques',
				'Boîte de réception Communauté',
				'API, MCP et CLI avec {essentialsKeys} clés API',
				'{essentialsStorage} de médias',
				'1 utilisateur'
			],
			cta: 'Commencer'
		},
		team: {
			name: 'Team',
			tagline: 'Pour les équipes qui planifient, relisent et publient ensemble.',
			listLabel: 'Tout ce qu’inclut Essentials, plus :',
			features: [
				'{teamChannels} canaux',
				'Membres d’équipe illimités',
				'Niveaux d’accès',
				'Validation des contenus',
				'Plusieurs espaces de travail',
				'{teamPosts} publications par mois sur X',
				'{teamKeys} clés API et plus de requêtes API',
				'{teamStorage} de médias'
			],
			cta: 'Commencer'
		},
		agency: {
			name: 'Agency',
			tagline: 'Pour les agences et les marques qui gèrent beaucoup de canaux.',
			listLabel: 'Tout ce qu’inclut Team, plus :',
			features: [
				'{agencyChannels} canaux',
				'{agencyPosts} publications par mois sur X',
				'{agencyKeys} clés API et le maximum de requêtes API',
				'{agencyStorage} de médias'
			],
			cta: 'Commencer'
		}
	},
	compare: {
		title: 'Comparez ce qu’inclut chaque offre',
		lede: 'Tous les réseaux, les agents IA, l’API, la boîte de réception et les Statistiques sont inclus dans toutes les offres. Ce qui change : les canaux, les personnes et les espaces de travail.',
		feature: 'Fonctionnalité',
		from: '{price} par mois',
		included: 'Inclus',
		notIncluded: 'Non inclus',
		values: {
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
					networks: 'Tous les réseaux, X compris',
					posts: 'Publications et threads programmés',
					xPosts: 'Publications par mois sur X',
					calendar: 'Calendrier en glisser-déposer',
					queue: 'Une file d’attente et des horaires de publication par canal',
					versions: 'Une version de chaque publication par canal',
					firstComment: 'Programmation du premier commentaire',
					shortLinks: 'Liens courts avec suivi des clics',
					groups: 'Groupes de canaux',
					media: 'Espace pour les médias'
				}
			},
			community: {
				name: 'Communauté',
				rows: {
					inbox: 'Réponse aux commentaires dans une seule boîte de réception',
					xReplies: 'Réponses lues par mois sur X',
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
					apiRequests: 'Requêtes API par mois, tous canaux connectés',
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
					'S’inscrire, connecter des canaux et rédiger ne coûte rien. Publier est gratuit pendant les {trial} premiers jours ; ensuite, les offres démarrent à {price} par mois pour {essentialsChannels} canaux.'
				]
			},
			{
				question: 'Y a-t-il un essai gratuit ?',
				answer: [
					'Oui, les {trial} premiers jours de chaque offre sont gratuits. Vous indiquez votre carte en choisissant l’offre, rien n’est débité ce jour-là, et nous vous écrivons avant le premier paiement. Si vous résiliez avant, vous ne payez rien.'
				]
			},
			{
				question: 'Qu’est-ce qui compte comme un canal ?',
				answer: [
					'Chaque compte sur lequel vous publiez : une chaîne YouTube, un compte TikTok, une Page Facebook. Trois chaînes YouTube comptent pour trois.'
				]
			},
			{
				question: 'Quelle offre me faut-il ?',
				answer: [
					'Essentials s’adresse à une personne, avec jusqu’à {essentialsChannels} canaux. Team ajoute un nombre illimité de membres, des niveaux d’accès, la validation des contenus et plusieurs espaces de travail, avec {teamChannels} canaux. Agency offre la même chose pour {agencyChannels} canaux au maximum.'
				]
			},
			{
				question: 'Et s’il me faut plus de canaux ?',
				answer: [
					'Passez à l’offre suivante dans les Paramètres quand vous le souhaitez. Vous ne payez que la différence pour le reste de la période.'
				]
			},
			{
				question: 'Puis-je changer de canaux plus tard ?',
				answer: [
					'Oui. Déconnectez-en un et connectez-en un autre quand vous le souhaitez. Seuls comptent les canaux connectés en même temps.'
				]
			},
			{
				question: 'Le nombre de publications est-il limité ?',
				answer: [
					'Seulement sur X, parce que X fait payer chaque publication. Essentials en inclut {essentialsPosts} par mois, Team {teamPosts} et Agency {agencyPosts} ; l’essai en inclut {trialPosts}. X facture plus cher les publications avec un lien : elles se vendent donc en pack, {linkPrice} les {linkPosts}.'
				]
			},
			{
				question: 'Les agents IA sont-ils inclus ?',
				answer: [
					'Oui, dans toutes les offres. Le serveur MCP, la CLI et l’API ne sont pas facturés à part : Claude, ChatGPT ou n’importe quel agent peut donc programmer pour vous.'
				]
			},
			{
				question: 'Vaut-il mieux payer au mois ou à l’année ?',
				answer: [
					'Les deux sont possibles. En facturation annuelle, vous payez {paid} mois pour une année complète : Essentials revient à {yearly} par an.'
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
