import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`). Prices arrive with their currency sign ("$5"), so never type a number or a
// sign next to one. Essentials and Team stay in English; the free plan is "Gratis" in running text.
const pricing: typeof en = {
	meta: {
		title: 'Precios de PostMovo: {free} canales gratis, después {price} por canal',
		description:
			'PostMovo es gratis hasta {free} canales. Después, Essentials cuesta {essentials} y Team {team} por canal al mes. La facturación anual te ahorra {months} meses.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo es gratis hasta {free} canales. Los planes de pago empiezan en {price} por canal al mes, o {yearly} con facturación anual.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '[Precios] que se adaptan a tus canales',
		text: 'Empieza gratis con hasta {free} canales. A partir de ahí pagas por cada canal conectado, y cada canal adicional cuesta menos.'
	},
	controls: {
		plans: 'Planes',
		channelCount: 'Número de canales',
		fewer: 'Menos canales',
		more: 'Más canales',
		oneChannel: '1 canal',
		channels: '{count} canales',
		billing: 'Frecuencia de facturación',
		monthly: 'Mensual',
		yearly: 'Anual',
		save: 'Ahorra {months} meses'
	},
	plans: {
		recommended: 'Recomendado',
		freeSub: 'Hasta {free} canales',
		perMonth: '/mes',
		billedYearly: '{total} facturados al año',
		billedMonthly: 'facturación mensual',
		// Read by screen readers on each card's button: "Empezar con el plan Team".
		ctaLabel: '{cta} con el plan {plan}',
		note: 'Todas las cuentas empiezan en el plan Gratis. Puedes probar Team gratis durante {trial} días, sin tarjeta. Mejora tu plan desde la aplicación cuando necesites más canales o quieras sumar a tu equipo.',
		free: {
			name: 'Gratis',
			tagline: 'Para empezar y probar todos los canales que te interesan.',
			listLabel: 'Incluye:',
			features: [
				'Hasta {free} canales, X no incluido',
				'Programación con calendario y cola',
				'{posts} publicaciones programadas por canal',
				'1 hilo programado',
				'{ideas} ideas, además de etiquetas y plantillas',
				'Bandeja de entrada de Comunidad',
				'Estadísticas',
				'Agentes de IA mediante MCP',
				'API REST, CLI y SDK con 1 clave de API',
				'1 usuario'
			],
			cta: 'Empieza gratis'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'Para creadores y negocios que publican en más canales.',
			listLabel: 'Todo lo del plan Gratis y además:',
			features: [
				'Todos los canales que contrates',
				'Canales de X',
				'Publicaciones programadas, hilos e ideas sin límite',
				'Grupos de canales',
				'1 usuario',
				'{essentialsKeys} claves de API y más solicitudes a la API'
			],
			cta: 'Empezar'
		},
		team: {
			name: 'Team',
			tagline: 'Para equipos y agencias que planifican, revisan y publican juntos.',
			listLabel: 'Todo lo de Essentials y además:',
			features: [
				'Miembros del equipo ilimitados',
				'Niveles de acceso',
				'Aprobación de contenido',
				'Varios espacios de trabajo',
				'{teamKeys} claves de API y el máximo de solicitudes a la API'
			],
			cta: 'Empezar'
		}
	},
	volume: {
		title: 'Cada canal adicional cuesta menos',
		text: 'Tus primeros canales se cobran a la tarifa completa. Pasados los primeros {first} canales, cada canal que añades es más barato, así que el precio medio por canal baja a medida que creces. Las tarifas son por canal y por mes con facturación mensual; con la facturación anual te ahorras {months} meses.',
		channels: 'Canales',
		each: '{price} cada uno'
	},
	compare: {
		title: 'Compara lo que incluye cada plan',
		lede: 'Los agentes de IA, la API, la bandeja de entrada y Estadísticas están en todos los planes. Los planes de pago añaden canales, extras de publicación y trabajo en equipo.',
		feature: 'Función',
		from: '{price} por canal al mes',
		included: 'Incluido',
		notIncluded: 'No incluido',
		values: {
			upTo: 'Hasta {free}',
			perChannel: 'Pago por canal',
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
					xChannels: 'Canales de X',
					posts: 'Publicaciones programadas por canal',
					threads: 'Hilos programados',
					calendar: 'Calendario con arrastrar y soltar',
					queue: 'Una cola y horarios de publicación para cada canal',
					versions: 'Una versión de cada publicación para cada canal',
					firstComment: 'Programación del primer comentario',
					shortLinks: 'Enlaces cortos con seguimiento de clics',
					groups: 'Grupos de canales',
					media: 'Biblioteca multimedia'
				}
			},
			community: {
				name: 'Comunidad',
				rows: {
					inbox: 'Responder comentarios desde una sola bandeja',
					savedReplies: 'Respuestas guardadas',
					score: 'Puntuación de comentarios'
				}
			},
			insights: {
				name: 'Estadísticas',
				rows: {
					insights: 'Estadísticas de canales y publicaciones',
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
					apiRequests: 'Solicitudes a la API al mes por cada uno de los 10 primeros canales',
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
					'Sí. Con el plan Gratis puedes conectar hasta {free} canales y programar publicaciones sin pagar nada. Los planes de pago empiezan en {price} por canal al mes, o {yearly} con facturación anual.'
				]
			},
			{
				question: '¿Hay una prueba gratuita?',
				answer: [
					'Sí. Cada cuenta puede iniciar desde la aplicación una prueba de {trial} días del plan Team, una sola vez y sin tarjeta. Cuando termina, vuelves al plan Gratis: tus canales siguen conectados y los que pasen de los primeros {free} quedan bloqueados hasta que mejores tu plan.'
				]
			},
			{
				question: '¿Qué cuenta como un canal?',
				answer: [
					'Cada cuenta en la que publicas: un canal de YouTube, una cuenta de TikTok, una página de Facebook. Tres canales de YouTube cuentan como tres.'
				]
			},
			{
				question: '¿Cómo cambia el precio con más canales?',
				answer: [
					'Los primeros {first} canales se cobran a la tarifa completa y cada canal posterior cuesta menos. La tabla de esta página muestra la tarifa de cada tramo de canales.'
				]
			},
			{
				question: '¿Me conviene pagar al mes o al año?',
				answer: [
					'Como prefieras. Con la facturación anual pagas {paid} meses por un año completo: un canal de Essentials sale entonces a {yearly} al mes en lugar de {price}.'
				]
			},
			{
				question: '¿Cuál es la diferencia entre Essentials y Team?',
				answer: [
					'Essentials es para una sola persona. Team añade miembros del equipo ilimitados, niveles de acceso, aprobación de contenido y varios espacios de trabajo.'
				]
			},
			{
				question: '¿Puedo añadir o quitar canales más adelante?',
				answer: [
					'Sí. Añade o quita canales de tu plan cuando quieras; el precio cambia con su número.'
				]
			},
			{
				question: '¿Están incluidos los agentes de IA?',
				answer: [
					'Sí, en todos los planes, incluido el Gratis. El servidor MCP, la CLI y la API no se cobran aparte, así que Claude, ChatGPT o cualquier agente puede programar por ti.'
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
