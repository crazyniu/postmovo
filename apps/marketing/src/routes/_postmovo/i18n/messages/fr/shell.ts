import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{trial}` and `{year}` are filled in by the page:
// keep them as they are. Product, channel and agent names stay in English.
const shell: typeof en = {
	skipToContent: 'Aller au contenu',
	// The button says the current language by its own name; this names the control for screen readers.
	language: 'Langue',
	nav: {
		home: 'Accueil PostMovo',
		primary: 'Navigation principale',
		openMenu: 'Ouvrir le menu',
		closeMenu: 'Fermer le menu',
		login: 'Se connecter',
		signup: 'Commencer pour {price}',
		pricing: 'Tarifs',
		menus: {
			features: 'Fonctionnalités',
			integrations: 'Intégrations',
			resources: 'Ressources'
		},
		features: {
			publish: {
				title: 'Publier',
				text: 'Planifiez et programmez vos publications sur un calendrier en glisser-déposer'
			},
			create: {
				title: 'Créer',
				text: 'Rassemblez vos idées sur un tableau et transformez-les en publications'
			},
			community: {
				title: 'Boîte de réception',
				text: 'Répondez aux commentaires de vos canaux dans une seule boîte de réception'
			},
			insights: {
				title: 'Analyses',
				text: 'Voyez quelles publications et quels canaux marchent le mieux'
			},
			collaborate: {
				title: 'Collaborer',
				text: 'Invitez votre équipe et validez les publications avant leur mise en ligne'
			},
			agents: {
				title: 'Agents IA',
				text: 'Laissez Claude, ChatGPT ou Cursor programmer pour vous'
			},
			mcp: {
				title: 'Serveur MCP',
				text: 'Une seule URL pour connecter n’importe quel client MCP'
			}
		},
		allFeatures: 'Voir toutes les fonctionnalités',
		integrations: {
			channels: 'Canaux',
			allChannels: 'Voir tous les canaux',
			agents: 'Agents IA',
			allAgents: 'Voir tous les agents IA',
			developers: 'Développeurs'
		},
		resources: {
			blog: {
				title: 'Blog',
				text: 'Guides sur la programmation de publications, les agents IA et la croissance'
			},
			news: {
				title: 'Actualités',
				text: 'Les nouveaux canaux et fonctionnalités dès leur sortie'
			},
			docs: {
				title: 'Documentation développeurs',
				text: 'Connectez PostMovo à vos agents, scripts et applications'
			},
			mcpSetup: {
				title: 'Configuration MCP',
				text: 'Des guides pas à pas pour chaque client IA'
			},
			support: {
				title: 'Assistance',
				text: 'Compte, facturation et demandes de canaux'
			}
		}
	},
	footer: {
		ready: {
			title: 'Prêt à vous lancer ?',
			// Each entry is one line.
			lines: [
				'Développez votre présence sur les réseaux sociaux avec PostMovo.',
				'Programmez, analysez et échangez avec votre audience.'
			]
		},
		tagline: 'Programmation agentique des réseaux sociaux, pour fondateurs et petites équipes.',
		columns: {
			features: 'Fonctionnalités',
			channels: 'Canaux',
			agents: 'Agents IA',
			resources: 'Ressources',
			company: 'Entreprise'
		},
		links: {
			blog: 'Blog',
			news: 'Actualités',
			docs: 'Documentation',
			n8n: 'Nœud n8n',
			sdk: 'SDK TypeScript',
			pricing: 'Tarifs',
			contact: 'Contact',
			terms: 'Conditions d’utilisation',
			privacy: 'Politique de confidentialité',
			refunds: 'Remboursements',
			dataDeletion: 'Suppression des données'
		},
		rights: '© {year} PostMovo. Tous droits réservés.'
	},
	cta: {
		title: 'Prêt à vous lancer ?',
		text: 'Connectez vos canaux et programmez votre première publication en quelques minutes. Les {trial} premiers jours sont gratuits.',
		button: 'Commencer pour {price}'
	}
};

export default shell;
