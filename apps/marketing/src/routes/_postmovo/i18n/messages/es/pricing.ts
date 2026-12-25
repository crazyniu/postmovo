import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'Precios de PostMovo: desde {price} al mes por {essentialsChannels} canales',
		description:
			'Essentials cuesta {essentials} al mes por {essentialsChannels} canales, Team {team} por {teamChannels} y Agency {agency} por {agencyChannels}. Los primeros {trial} días son gratis y el pago anual te ahorra {months} meses.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'Los planes empiezan en {price} al mes, o {yearly} al año, por {essentialsChannels} canales. Los primeros {trial} días de cualquier plan son gratis.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'Un [precio fijo] para todos tus canales',
		text: 'Elige el plan con canales suficientes. Todas las redes, la cola y los agentes de IA están en todos, y los primeros {trial} días son gratis.'
	},
	controls: {
		plans: 'Planes',
		channels: '{count} canales',
		billing: 'Frecuencia de facturación',
		monthly: 'Mensual',
		yearly: 'Anual',
		save: 'Ahorra {months} meses'
	},
	plans: {
		recommended: 'Recomendado',
		perMonth: '/mes',
		billedYearly: '{total} facturados al año',
		billedMonthly: 'facturación mensual',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} con el plan {plan}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'Los planes de pago abren pronto. Hasta entonces, una cuenta nueva es gratis para {free} canales y puede probar Team durante {trial} días sin tarjeta.',
		note: 'Registrarte, conectar canales y escribir publicaciones es gratis y no pide tarjeta. Eliges un plan cuando sale tu primera publicación.',
		essentials: {
			name: 'Essentials',
			tagline: 'Para una persona que publica en unos cuantos canales.',
			listLabel: 'Incluye:',
			features: [
				'{essentialsChannels} canales',
				'Todas las redes, X incluida',
				'Publicaciones e hilos programados sin límite',
				'{essentialsPosts} publicaciones al mes en X',
				'Ideas sin límite',
				'Analíticas',
				'Bandeja de entrada para comentarios',
				'API, MCP y CLI con {essentialsKeys} claves de API',
				'{essentialsStorage} para tus archivos',
				'1 usuario'
			],
			cta: 'Empezar'
		},
		team: {
			name: 'Team',
			tagline: 'Para equipos que planifican, revisan y publican juntos.',
			listLabel: 'Todo lo de Essentials y además:',
			features: [
				'{teamChannels} canales',
				'Miembros del equipo ilimitados',
				'Niveles de acceso',
				'Aprobación de contenido',
				'Varios espacios de trabajo',
				'{teamPosts} publicaciones al mes en X',
				'{teamKeys} claves de API y más solicitudes a la API',
				'{teamStorage} para tus archivos'
			],
			cta: 'Empezar'
		},
		agency: {
			name: 'Agency',
			tagline: 'Para agencias y marcas con muchos canales.',
			listLabel: 'Todo lo de Team y además:',
			features: [
				'{agencyChannels} canales',
				'{agencyPosts} publicaciones al mes en X',
				'{agencyKeys} claves de API y el máximo de solicitudes a la API',
				'{agencyStorage} para tus archivos'
			],
			cta: 'Empezar'
		}
	},
	compare: {
		title: 'Compara lo que incluye cada plan',
		lede: 'Todas las redes, los agentes de IA, la API, la bandeja de entrada y las analíticas están en todos los planes. Cambian los canales, las personas y los espacios de trabajo.',
		feature: 'Función',
		from: '{price} al mes',
		included: 'Incluido',
		notIncluded: 'No incluido',
		values: {
			unlimited: 'Sin límite',
			several: 'Varios'
		},
		groups: {
			create: {
				name: 'Crear',
				rows: {
					ideas: 'Tablero de ideas',
					tags: 'Etiquetas',
					templates: 'Plantillas de publicaciones',
					drafts: 'Borradores'
				}
			},
			publish: {
				name: 'Publicar',
				rows: {
					channels: 'Canales',
					networks: 'Todas las redes, X incluida',
					posts: 'Publicaciones e hilos programados',
					xPosts: 'Publicaciones al mes en X',
					calendar: 'Calendario con arrastrar y soltar',
					queue: 'Una cola y horarios de publicación para cada canal',
					versions: 'Una versión de cada publicación para cada canal',
					firstComment: 'Programación del primer comentario',
					shortLinks: 'Enlaces cortos con seguimiento de clics',
					groups: 'Grupos de canales',
					media: 'Espacio para archivos'
				}
			},
			community: {
				name: 'Bandeja de entrada',
				rows: {
					inbox: 'Responder comentarios desde una sola bandeja',
					xReplies: 'Respuestas al mes leídas en X',
					savedReplies: 'Respuestas guardadas',
					score: 'Puntuación de comentarios'
				}
			},
			insights: {
				name: 'Analíticas',
				rows: {
					insights: 'Analíticas de canales y publicaciones',
					reports: 'Informes en PDF y Markdown',
					goal: 'Objetivo de publicación y racha'
				}
			},
			collaborate: {
				name: 'Colaborar',
				rows: {
					users: 'Usuarios',
					access: 'Niveles de acceso',
					approval: 'Aprobación de contenido',
					workspaces: 'Espacios de trabajo'
				}
			},
			agents: {
				name: 'Agentes de IA y desarrolladores',
				rows: {
					mcp: 'Servidor MCP para Claude, ChatGPT, Cursor y más',
					api: 'API REST y SDK de TypeScript',
					apiKeys: 'Claves de API por persona',
					apiRequests: 'Solicitudes a la API al mes, con todos los canales conectados',
					cli: 'CLI y nodo de n8n',
					webhooks: 'Webhooks'
				}
			},
			support: {
				name: 'Soporte',
				rows: {
					email: 'Soporte por correo electrónico'
				}
			}
		}
	},
	faq: {
		title: 'Preguntas frecuentes',
		items: [
			{
				question: '¿PostMovo es gratis?',
				answer: [
					'Registrarte, conectar canales y escribir publicaciones no cuesta nada. Publicar es gratis durante los primeros {trial} días; después, los planes empiezan en {price} al mes por {essentialsChannels} canales.'
				]
			},
			{
				question: '¿Hay una prueba gratuita?',
				answer: [
					'Sí, los primeros {trial} días de cualquier plan son gratis. Indicas tu tarjeta al elegir el plan, ese día no se cobra nada y te avisamos por correo antes del primer pago. Si cancelas antes, no pagas nada.'
				]
			},
			{
				question: '¿Qué cuenta como un canal?',
				answer: [
					'Cada cuenta en la que publicas: un canal de YouTube, una cuenta de TikTok, una página de Facebook. Tres canales de YouTube cuentan como tres.'
				]
			},
			{
				question: '¿Qué plan necesito?',
				answer: [
					'Essentials es para una persona con hasta {essentialsChannels} canales. Team añade miembros del equipo ilimitados, niveles de acceso, aprobación de contenido y varios espacios de trabajo, con {teamChannels} canales. Agency es lo mismo para hasta {agencyChannels} canales.'
				]
			},
			{
				question: '¿Y si necesito más canales?',
				answer: [
					'Cambia al siguiente plan desde Ajustes cuando quieras. Solo pagas la diferencia por el resto del periodo.'
				]
			},
			{
				question: '¿Puedo cambiar de canales más adelante?',
				answer: [
					'Sí. Desconecta uno y conecta otro cuando quieras. Solo cuentan los canales conectados al mismo tiempo.'
				]
			},
			{
				question: '¿Hay un límite de publicaciones?',
				answer: [
					'Solo en X, porque X cobra por cada publicación. Ahí, Essentials incluye {essentialsPosts} al mes, Team {teamPosts} y Agency {agencyPosts}; la prueba incluye {trialPosts}. X cobra más por las publicaciones con enlace, así que van en un paquete aparte: {linkPrice} por {linkPosts}.'
				]
			},
			{
				question: '¿Están incluidos los agentes de IA?',
				answer: [
					'Sí, en todos los planes. El servidor MCP, la CLI y la API no se cobran aparte, así que Claude, ChatGPT o cualquier agente puede programar por ti.'
				]
			},
			{
				question: '¿Me conviene pagar al mes o al año?',
				answer: [
					'Como prefieras. Con la facturación anual pagas {paid} meses por un año completo: Essentials queda en {yearly} al año.'
				]
			},
			{
				question: '¿Quién se encarga del impuesto sobre las ventas y del IVA?',
				answer: [
					'Los pagos los gestiona nuestro revendedor, que también se encarga del impuesto sobre las ventas y del IVA. Puedes cancelar cuando quieras desde Ajustes.'
				]
			},
			{
				question: '¿Hay reembolsos?',
				answer: ['Sí. La política de reembolsos, más abajo, explica cuándo y cómo.']
			}
		]
	},
	refund: 'Leer la política de reembolsos'
};

export default pricing;
