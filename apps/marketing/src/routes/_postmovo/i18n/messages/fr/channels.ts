import type en from '../en/channels';

// Channels index (`index`) and channel page (`page`) texts. Filled in by the page, keep as they
// are: `{name}` (a network's name), `{formats}` / `{formatsText}` (from `pages.formats`),
// `{names}` ("A, B et C"), `{open}` ("A, B ou C"), `{count}`, `{free}`, `{pricing}`.
// `{name}` must never follow a word that elides or agrees with it: no "de {name}", "d’{name}",
// "que {name}", "le {name}". Write "sur {name}", "pour {name}", "publications {name}",
// "quand {name}". The same goes for `{formatsText}`: "vos {formatsText}", never "de {formatsText}".
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count} CANAUX',
		title: 'Tous vos canaux, un seul calendrier',
		lead: 'Programmez publications et vidéos sur {count} réseaux, donnez à chacun sa propre version et voyez ce qui a marché. Certains réseaux doivent approuver notre application avant que nos clients puissent les connecter ; nous les ouvrons à mesure que les approbations arrivent.',
		// The mark on each channel's card.
		availableNow: 'Déjà disponible',
		openingSoon: 'Bientôt disponible',
		band: {
			title: 'Une publication, tous vos canaux',
			text: 'Connectez vos canaux et programmez votre première publication en quelques minutes. C’est gratuit jusqu’à {free} canaux.'
		},
		faq: [
			{
				question: 'Quels canaux puis-je connecter dès aujourd’hui ?',
				answer: [
					'{names} sont ouverts dès maintenant. Les autres ouvriront à mesure que chaque réseau approuvera notre application ; leur page indique où ils en sont.'
				]
			},
			{
				question: 'Pourquoi un réseau doit-il approuver PostMovo ?',
				answer: [
					'De nombreux réseaux examinent les applications avant de les autoriser à publier au nom de leurs utilisateurs. Nous n’ouvrons un tel canal qu’une fois cet examen terminé : ce que vous connectez fonctionne ainsi comme nous le décrivons.'
				]
			},
			{
				question: 'Puis-je publier le même contenu sur plusieurs canaux ?',
				answer: [
					'Oui. Rédigez une publication, choisissez les canaux et donnez à chacun son texte, ses médias et ses paramètres avant de programmer.'
				]
			},
			{
				question: 'Combien coûte chaque canal ?',
				answer: ['{pricing}']
			},
			{
				question: 'Il manque un réseau ?',
				answer: ['Demandez-le depuis la fenêtre de connexion d’un canal, dans l’application.']
			}
		]
	},
	page: {
		title: 'Outil de programmation {name} : {formatsText}',
		lead: 'Programmez en masse vos {formatsText} sur {name}, laissez votre agent IA les rédiger et gérez tous les commentaires depuis un seul tableau de bord. PostMovo associe la rédaction par IA à de vraies statistiques : votre canal {name} reste actif sans que vous ayez à le surveiller.',
		leadPublish:
			'Programmez en masse vos {formatsText} sur {name}, laissez votre agent IA les rédiger et retrouvez-les dans un seul calendrier avec vos autres canaux. Votre canal {name} reste actif sans que vous ayez à le surveiller.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: 'Déjà disponible',
		opensWhenApproved: 'Ouvrira quand {name} aura approuvé notre application',
		// Names the four cards under the headline for screen readers.
		cardsLabel: 'Fonctionnalités pour {name}',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: 'Programmez vos publications {name} en masse',
				text: 'Mettez en file d’attente vos {formatsText} pour un mois entier, en quelques minutes. Donnez à {name} ses propres créneaux de publication : PostMovo garde le canal actif, sans rappels ni course de dernière minute.'
			},
			planner: {
				title: 'Planificateur de contenu {name} propulsé par l’IA',
				text: 'Demandez à Claude, ChatGPT ou Codex une semaine de publications {name}. Ils rédigent les légendes avec votre ton et les déposent sur votre calendrier sous forme de brouillons, prêts à être relus.'
			},
			inbox: {
				title: 'Répondez à tous les commentaires {name} dans une seule boîte de réception',
				text: 'Fini les allers-retours entre les onglets. Lisez les commentaires {name} et répondez-y dans PostMovo, avec des réponses enregistrées et un filtre pour ceux qui demandent votre attention.'
			},
			everyNetwork: {
				title: 'Publiez sur {name} et sur tous les autres réseaux',
				text: 'Rédigez une seule fois et donnez à {name} et à vos autres canaux leur propre version de la même publication, chacune avec son texte, ses médias et ses paramètres.'
			},
			analytics: {
				title: 'Des statistiques {name} vraiment utiles',
				text: 'Voyez quelles publications {name} génèrent des vues et de l’engagement, comparez-les équitablement et programmez davantage de ce qui marche déjà.'
			},
			teams: {
				title: 'Pensé pour les équipes',
				text: 'Invitez vos collègues et décidez qui rédige les publications {name} et qui les valide.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title:
				'Planifiez, programmez vos publications {name} et développez l’engagement, le tout dans une seule application',
			text: 'Un outil de programmation {name} doit faire plus que publier à l’heure. PostMovo réunit votre agent IA, un calendrier de contenu partagé, une boîte de réception pour les commentaires et de vrais chiffres : tout votre marketing {name} tient dans une seule fenêtre au lieu de cinq.',
			textPublish:
				'Un outil de programmation {name} doit faire plus que publier à l’heure. PostMovo réunit votre agent IA, un calendrier de contenu partagé et la validation en équipe : tout votre travail sur {name} tient dans une seule fenêtre au lieu de cinq.',
			allInOne: {
				title: 'L’outil marketing {name} tout-en-un',
				text: 'Programmez vos {formatsText} sur un calendrier hebdomadaire ou mensuel, rédigez vos légendes avec l’IA et validez en équipe, le tout depuis une seule fenêtre conçue pour les équipes qui publient pour de bon.'
			},
			ai: {
				title: 'Accélérez la création de contenu {name} grâce à l’IA',
				text: 'Fini la zone de saisie vide. Connectez Claude, ChatGPT ou Codex via MCP : ils rédigent vos légendes {name} avec votre ton et les ajoutent à votre calendrier de contenu, prêtes à être programmées ou relues.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: 'Diffusez votre contenu {name} sur tous les réseaux',
				text: 'Rédigez une publication et publiez-la sur {names} en un seul clic. Chaque réseau reçoit sa propre légende, ses médias et ses paramètres.'
			},
			approvals: {
				title: 'La validation en équipe, sans tableur',
				text: 'Invitez éditeurs, relecteurs et clients. Décidez qui rédige les publications {name} et qui les valide, et cessez de courir après les validations dans les fils de discussion.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: 'Sachez ce qui marche sur {name}',
				text: 'Consultez les vues et l’engagement de chaque publication, triez-les pour repérer celles qui ont marché et programmez-en d’autres du même genre.'
			},
			inbox: {
				title: 'Tout dans une seule boîte de réception',
				text: 'Gardez {name} à côté des canaux où votre audience vous répond, et répondez aux commentaires depuis une seule boîte de réception.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt:
				'Planifie les publications {name} de la semaine prochaine autour de notre carte de printemps et programme-les sur les prochains créneaux libres.',
			reply:
				'J’ai rédigé cinq publications {name} et je les ai ajoutées à votre file d’attente, du lundi au vendredi.',
			firstPost: 'Le printemps est là, et notre nouvelle carte aussi 🌸',
			secondPost: 'En coulisses : notre première séance photo au lever du soleil'
		},
		youtube: {
			ai: 'Connectez Claude, ChatGPT ou Codex via MCP : ils rédigent vos titres et descriptions YouTube avec votre ton et les enregistrent comme brouillons. Vous validez chaque mise en ligne dans PostMovo.',
			prompt:
				'Planifie les vidéos YouTube de la semaine prochaine autour de notre carte de printemps et enregistre-les comme brouillons.',
			reply:
				'J’ai enregistré cinq brouillons YouTube, du lundi au vendredi. Ouvrez-les dans PostMovo pour valider chacun d’eux.',
			bulk: 'Ajoutez autant de publications que vous voulez à la file d’attente YouTube, ou faites glisser des brouillons sur le calendrier. Votre agent IA peut préparer les brouillons de toute une semaine, et vous validez chacun d’eux.',
			assistant:
				'Votre assistant peut les préparer. Connectez-le au serveur MCP de PostMovo et demandez-lui des brouillons YouTube, puis ouvrez chaque brouillon dans PostMovo pour le programmer ou le publier vous-même. L’assistant ne voit ni vos commentaires, ni vos chiffres, ni les informations de votre chaîne YouTube.',
			api: 'Oui, pour les brouillons. L’API REST, le SDK et la CLI créent des brouillons YouTube avec la vidéo, le titre et la description. Vous validez chaque mise en ligne dans PostMovo, et des webhooks vous préviennent quand la vidéo est publiée.'
		},
		limits: {
			title: '{name} : limites de caractères et de médias',
			text: 'Ce que peut contenir une publication {name}. PostMovo vérifie chaque publication selon ces limites avant sa programmation.',
			rows: {
				text: 'Caractères',
				images: 'Images par publication',
				video: 'Vidéo',
				comments: 'Commentaires dans PostMovo',
				insights: 'Chiffres dans Statistiques',
				deletes: 'Supprimer une publication envoyée'
			},
			yes: 'Oui',
			no: 'Non',
			all: 'Toutes les limites de médias'
		},
		networks: {
			facebook: {
				connect: 'Connectez-vous avec Facebook et choisissez une Page que vous gérez.',
				rule: 'Une publication contient plusieurs photos ou une vidéo. Une story contient une seule photo ou vidéo.'
			},
			instagram: {
				connect:
					'Il faut un compte professionnel ou créateur. Connectez-vous avec Instagram, ou avec Facebook si le compte est lié à une Page.',
				rule: 'Un carrousel peut mêler photos et vidéos. Une story est publiée sans légende.'
			},
			threads: {
				connect: 'Connectez-vous avec votre compte Threads.',
				rule: 'Un emoji compte pour plus d’un caractère, et un texte plus long peut partir sous forme de fil.'
			},
			linkedin: {
				connect:
					'Connectez-vous avec LinkedIn et publiez sur votre profil ou sur une Page que vous gérez.',
				rule: 'En plus des images et de la vidéo, une publication peut contenir un document PDF, Word ou PowerPoint. Les publications suivantes d’un fil apparaissent en commentaires.'
			},
			bluesky: {
				connect:
					'Saisissez votre identifiant et un mot de passe d’application, à créer dans Bluesky sous Settings › Privacy and security › App passwords.',
				rule: 'Une publication contient soit des images, soit une vidéo. Un GIF animé est publié comme une vidéo.'
			},
			x: {
				connect: 'Connectez-vous avec X. Publier sur X demande un forfait PostMovo payant.',
				rule: 'Chaque lien compte autant, quelle que soit sa longueur. Les comptes X Premium peuvent écrire des textes bien plus longs.'
			},
			tiktok: {
				connect: 'Connectez-vous avec un compte TikTok personnel ou professionnel.',
				rule: 'Une publication est une vidéo ou une série de photos, jamais du texte seul.'
			},
			youtube: {
				connect: 'Connectez-vous avec Google et choisissez la chaîne.',
				rule: 'Chaque envoi est une vidéo avec un titre. Les vidéos courtes, verticales ou carrées, sortent en Shorts.'
			},
			googlebusiness: {
				connect:
					'Connectez-vous avec le compte Google qui gère la fiche et choisissez l’établissement.',
				rule: 'Une actualité peut aussi être une offre ou un événement. Google examine chacune avant de l’afficher.'
			},
			pinterest: {
				connect: 'Connectez un compte professionnel Pinterest.',
				rule: 'Chaque épingle va dans l’un de vos tableaux, et une épingle vidéo a besoin d’une image de couverture.'
			},
			mastodon: {
				connect: 'Saisissez l’adresse de votre serveur et connectez-vous-y.',
				rule: 'Chaque lien compte autant, quelle que soit sa longueur. Votre serveur peut fixer ses propres limites.'
			},
			discord: {
				connect:
					'Ajoutez le bot PostMovo à un serveur que vous gérez, ou collez l’adresse d’un webhook.',
				rule: 'Ici, PostMovo ne fait qu’envoyer des messages ; les réponses restent dans Discord.'
			},
			telegram: {
				connect:
					'Ajoutez le bot PostMovo à votre canal ou groupe comme administrateur autorisé à publier, puis envoyez-y une commande.',
				rule: 'Le texte sous une image ou une vidéo a une limite plus courte. Ce qui ne tient pas suit dans un second message.'
			},
			slack: {
				connect:
					'Autorisez PostMovo dans votre espace de travail Slack, puis choisissez les canaux où il publie.',
				rule: 'Pour un canal privé, invitez d’abord PostMovo. Il envoie vos publications et ne lit pas vos conversations.'
			},
			tumblr: {
				connect:
					'Connectez-vous avec Tumblr. Les publications vont sur votre blog principal, sauf si vous en choisissez un autre.',
				rule: 'Une publication contient des images ou une vidéo.'
			},
			wordpress: {
				connect:
					'Saisissez l’adresse de votre site, votre identifiant et un mot de passe d’application créé dans Users › Profile.',
				rule: 'Un article a besoin d’un titre. Le Markdown devient titres, listes et liens.'
			},
			devto: {
				connect: 'Collez une clé API de Settings › Extensions sur DEV.',
				rule: 'Un article a besoin d’un titre et peut porter des tags. Sa couverture est un lien vers une image.'
			},
			hashnode: {
				connect: 'Collez votre jeton d’accès. Le blog a besoin de Hashnode Pro.',
				rule: 'Un article a besoin d’un titre et paraît sur le blog que vous choisissez.'
			},
			nostr: {
				connect: 'Saisissez votre clé privée. PostMovo la conserve chiffrée.',
				rule: 'Un relais peut fixer sa propre limite, plus courte.'
			},
			twitch: {
				connect: 'Connectez-vous avec Twitch. PostMovo écrit dans le chat de votre propre chaîne.',
				rule: 'Un message est une ligne de texte, sans image.'
			},
			kick: {
				connect: 'Connectez-vous avec Kick. PostMovo écrit dans le chat de votre propre chaîne.',
				rule: 'Un message est une ligne de texte, sans image.'
			},
			dribbble: {
				connect:
					'Connectez-vous avec Dribbble. Votre compte doit être autorisé à envoyer des shots.',
				rule: 'Un shot est une image au format 4:3 avec un titre et peut porter des tags.'
			},
			whop: {
				connect: 'Collez une clé API du tableau de bord développeur de Whop.',
				rule: 'Chaque publication va dans le forum que vous choisissez.'
			},
			listmonk: {
				connect:
					'Saisissez l’adresse de votre serveur et un utilisateur API créé dans Admin › Users.',
				rule: 'Une campagne a besoin d’un objet et d’une liste.'
			},
			pixelfed: {
				connect: 'Saisissez l’adresse de votre serveur et connectez-vous-y.',
				rule: 'Une publication est une photo ou un album. Votre serveur peut fixer ses propres limites.'
			},
			peertube: {
				connect:
					'Saisissez l’adresse de votre serveur, votre identifiant et votre mot de passe. PostMovo ne conserve pas le mot de passe.',
				rule: 'Une vidéo a besoin d’un titre et d’une chaîne. Elle apparaît une fois traitée par votre serveur.'
			},
			lemmy: {
				connect: 'Saisissez l’adresse de votre serveur, votre identifiant et votre mot de passe.',
				rule: 'Chaque publication a besoin d’un titre et d’une communauté, dont les règles s’appliquent. Elle contient du texte, un lien ou une image.'
			},
			piefed: {
				connect: 'Saisissez l’adresse de votre serveur, votre identifiant et votre mot de passe.',
				rule: 'Chaque publication a besoin d’un titre et d’une communauté, dont les règles s’appliquent. Elle contient du texte, un lien ou une image.'
			}
		},
		band: {
			title: '{name}, en toute simplicité',
			text: 'Rédigez à l’avance un mois de publications {name} et programmez leur mise en ligne au bon moment : il vous reste plus de temps pour ce que vous aimez.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'Comment programmer des publications automatiques sur {name} avec PostMovo ?',
				answer:
					'Connectez votre compte {name} dans Canaux, définissez ses créneaux de publication, puis ajoutez des publications à la file d’attente {name}. Chacune prend le prochain créneau libre, et PostMovo la publie à cette heure-là.'
			},
			bulk: {
				question: 'Comment programmer plusieurs publications {name} en une fois ?',
				answer:
					'Ajoutez autant de publications que vous voulez à la file d’attente {name}, ou faites glisser des brouillons sur le calendrier. Vous pouvez aussi demander à votre agent IA de planifier et de programmer toute une semaine en une seule demande.'
			},
			formats: {
				question: 'Que puis-je publier sur {name} ?',
				answer:
					'{formats}. L’éditeur de publication affiche les paramètres pris en charge par {name} et vérifie les limites de longueur et de médias avant la programmation.'
			},
			available: {
				question: 'Puis-je connecter {name} dès aujourd’hui ?',
				answerOpen: 'Oui. Vous pouvez connecter {name} dès aujourd’hui.',
				answerDraft:
					'Oui. Vous pouvez connecter {name} dès aujourd’hui. Tant que {name} examine la publication directe, vos posts arrivent en brouillon dans votre boîte de réception {name} et vous les publiez dans l’application.',
				answerLater:
					'{name} ouvrira pour nos clients quand {name} aura approuvé notre application. Commencez gratuitement dès maintenant avec {open}, puis connectez {name} dès l’ouverture.'
			},
			free: {
				question: 'Existe-t-il un outil de programmation {name} gratuit ?',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} fait partie des offres payantes, à partir de {price} par canal et par mois, ou {yearly} en facturation annuelle. L’offre gratuite couvre {free} autres canaux.'
			},
			analytics: {
				question: 'Quelles statistiques {name} PostMovo affiche-t-il ?',
				answer:
					'Les vues, l’engagement et l’évolution des abonnés pour votre canal {name} et pour chaque publication, avec un rapport que vous pouvez exporter.'
			},
			assistant: {
				question:
					'Puis-je programmer des publications {name} depuis Claude ou un autre assistant IA ?',
				answer:
					'Oui. Connectez votre assistant au serveur MCP de PostMovo et demandez-lui de rédiger ou de programmer des publications {name}. Tout apparaît sur votre calendrier, où vous pouvez d’abord relire.'
			},
			api: {
				question: 'PostMovo propose-t-il une API publique pour programmer sur {name} ?',
				answer:
					'Oui. L’API REST, le SDK et la CLI créent et programment des publications {name} comme le fait l’application, et des webhooks vous préviennent de leur mise en ligne.'
			}
		}
	}
};

export default channels;
