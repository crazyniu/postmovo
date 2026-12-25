import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page.
const home: typeof en = {
	meta: {
		title: 'Programar publicaciones en redes: {trial} días gratis - PostMovo',
		description:
			'Programa publicaciones y videos en {count} redes sociales desde un solo calendario, a mano o con ChatGPT y Claude. Los primeros {trial} días son gratis.'
	},
	hero: {
		title: 'Programa y publica en tus redes sociales [desde un solo lugar]',
		sub: 'Escribe una publicación una vez, ponla en cola para {count} redes, responde comentarios y descubre qué funciona. Hazlo tú o deja que ChatGPT o Claude lo hagan por ti.',
		cta: 'Empieza gratis',
		note: 'Gratis los primeros {trial} días',
		channelsLabel: 'Canales compatibles'
	},
	film: {
		watch: 'Ver el vídeo',
		title: 'PostMovo en {seconds} segundos',
		description:
			'Un vídeo corto sin voz: escribe una publicación una vez, ajústala para cada red, llega a todas desde un calendario, deja que un asistente de IA planifique tus vídeos y responda tus comentarios, haz lo mismo desde el móvil, descubre qué funcionó y úsalo en tu propio servidor.'
	},
	core: {
		heading: 'Funciones principales',
		learnMore: 'Más información',
		publish: {
			label: 'Publicar',
			title: 'Planifica la semana y publica a la hora prevista',
			text: 'Ten todas tus publicaciones a la vista en un solo calendario. Dale a cada canal su propia cola y sus horarios de publicación, y PostMovo lo publica todo a su hora.'
		},
		create: {
			label: 'Crear',
			title: 'Guarda todas tus ideas y convierte las mejores en publicaciones',
			text: 'Guarda las ideas en cuanto se te ocurran, etiquétalas y conviértelas en publicaciones cuando llegue el momento.'
		},
		community: {
			label: 'Bandeja de entrada',
			title: 'Responde los comentarios desde un solo lugar',
			text: 'Lee y responde los comentarios de tus canales en una sola lista, con respuestas guardadas para las preguntas que te hacen cada semana.'
		},
		insights: {
			label: 'Analíticas',
			title: 'Descubre qué funciona',
			text: 'Mira cómo van tus canales y publicaciones, encuentra lo que funcionó y exporta un informe cuando lo necesites.'
		}
	},
	more: {
		heading: 'Y más',
		collaborate: {
			title: 'Colaborar',
			text: 'Reúne a tu equipo en un mismo espacio de trabajo con roles y haz que las publicaciones esperen aprobación antes de salir.'
		},
		agents: {
			title: 'Asistentes de IA',
			text: 'Conecta ChatGPT, Claude, Cursor y otros asistentes. Redactan y programan publicaciones en tu espacio de trabajo.'
		},
		api: {
			title: 'API y automatización',
			text: 'Una API REST, webhooks, un SDK de TypeScript, una CLI y un nodo de n8n para todo lo que quieras automatizar.'
		}
	},
	channels: {
		title: 'Conecta tus canales'
	},
	assistant: {
		eyebrow: 'MCP · API · Agentes',
		title: 'Planifica y publica [desde tu asistente de IA]',
		text: 'Conecta PostMovo con ChatGPT o Claude y gestiona tus publicaciones desde una conversación. Al conectarlo, permites el acceso a un espacio de trabajo o a todos.',
		askLabel: 'Pregunta:',
		ask: '«¿Cuáles fueron mis mejores publicaciones de este mes?» Tu asistente lee las cifras en PostMovo.',
		planLabel: 'Planifica:',
		plan: 'Convierte lo que funcionó en las publicaciones de la próxima semana.',
		postLabel: 'Publica:',
		post: 'Las publicaciones entran en tu cola, a las horas que tú hayas fijado.',
		learnMore: 'Más información',
		docs: 'Leer la documentación',
		chatPrompt:
			'Programa los tres Shorts de esta semana en YouTube, TikTok e Instagram, uno al día a las 6 de la tarde.',
		chatReply:
			'Listo. Encontré tus tres videos, escribí un texto para cada red y los puse en cola para el lunes, el miércoles y el viernes a las 18:00. Solo falta que apruebes los de YouTube en PostMovo.',
		chatDone: 'Programado en PostMovo',
		chatApp: {
			using: 'Usando PostMovo',
			newChat: 'Nuevo chat',
			search: 'Buscar chats',
			library: 'Biblioteca',
			ask: 'Pregunta lo que quieras'
		}
	},
	youtube: {
		title: 'Tú apruebas cada vídeo y cada respuesta en YouTube',
		text: 'PostMovo usa YouTube API Services para publicar tus vídeos y mostrar sus comentarios y cifras. Nada llega a YouTube sin tu aprobación.',
		approve: {
			title: 'Tú revisas cada vídeo',
			text: 'Inicias sesión en PostMovo, revisas el vídeo, el título y los ajustes, y lo programas o lo publicas tú. También envías tú cada respuesta a un comentario.'
		},
		assistants: {
			title: 'Los asistentes de IA y las aplicaciones preguntan antes',
			text: 'Lo que ChatGPT, Claude, la API, la CLI o n8n programan para YouTube espera hasta que lo apruebas en PostMovo. Si cambian el vídeo, el texto o los ajustes, te lo preguntamos de nuevo.'
		},
		data: {
			title: 'Tú decides quién ve tus datos',
			text: 'Un asistente o una aplicación ve tu canal de YouTube, tus comentarios y tus cifras solo si lo conectas, y solo en los espacios de trabajo que eliges. Puedes quitarle el acceso en cualquier momento.'
		},
		privacy: 'Leer la política de privacidad',
		docs: 'Cómo funciona la aprobación'
	},
	resources: {
		eyebrow: 'Recursos',
		title: 'Aprende, crea y recibe ayuda',
		text: 'Guías para publicar mejor, documentación para crear con PostMovo y ayuda cuando la necesites.'
	},
	facts: {
		eyebrow: 'Sin sorpresas',
		title: 'Los números, por delante',
		text: 'Qué cubre PostMovo y cuánto cuesta, antes de registrarte.',
		button: 'Ver precios',
		networks: 'redes sociales en las que publicar',
		assistants: 'asistentes y agentes de IA que puedes conectar',
		trial: 'días gratis para probarlo',
		price: 'al mes por {essentialsChannels} canales, o {yearly} al año'
	},
	cta: {
		title: 'Pon tus redes sociales [en horario]',
		note: 'Gratis los primeros {trial} días. Registrarte no pide tarjeta.'
	},
	faq: {
		title: 'Preguntas frecuentes',
		items: [
			{
				question: '¿Qué es PostMovo?',
				answer: [
					'PostMovo es una herramienta para programar publicaciones en redes sociales. Escribes una publicación una vez, eliges los canales y PostMovo la publica en cada uno a la hora programada. Los comentarios y los resultados vuelven al mismo lugar.',
					'También puedes dejar que un asistente de IA como ChatGPT o Claude planifique, redacte y programe las publicaciones por ti. Todo acaba en un mismo calendario.'
				]
			},
			{
				question: '¿Con qué redes sociales es compatible PostMovo?',
				answer: [
					'PostMovo publica en {channels}.',
					'Hoy puedes conectar {live} de ellas, entre otras YouTube, Discord, Bluesky, Mastodon, Tumblr y WordPress. Las demás se irán abriendo a medida que cada red apruebe nuestra aplicación.'
				]
			},
			{
				question: '¿Puedo publicar el mismo contenido en varias redes a la vez?',
				answer: [
					'Sí. Escribe una publicación una vez, elige los canales y PostMovo crea una versión propia para cada uno, así puedes cambiar el texto, los archivos multimedia o los ajustes de cada red antes de que salga.'
				]
			},
			{
				question:
					'¿Pueden los asistentes de IA como ChatGPT o Claude publicar a través de PostMovo?',
				answer: [
					'Sí. Añade una URL de MCP ({mcpUrl}) a tu asistente, inicia sesión en PostMovo y permite el acceso a un espacio de trabajo o a todos. A partir de ahí, el asistente puede ver tus canales, redactar publicaciones, programarlas e informarte de los resultados.',
					'En YouTube, cada vídeo y cada respuesta a un comentario esperan a que los apruebes en PostMovo.'
				]
			},
			{
				question: '¿PostMovo tiene API y webhooks?',
				answer: [
					'Sí. Todas las cuentas incluyen la API REST para publicaciones, archivos multimedia y canales, webhooks para eventos de publicaciones y canales, un SDK de TypeScript, una CLI y un nodo de n8n.',
					'Los vídeos y las respuestas para YouTube que llegan por la API esperan a que los apruebes en PostMovo.'
				]
			},
			{
				question: '¿Qué estadísticas muestra PostMovo?',
				answer: [
					'La sección Analíticas muestra las visualizaciones, la interacción, los seguidores y más datos de cada publicación y canal, tomados de la API oficial de cada red. Puedes exportar un informe en PDF o compartir un resumen como publicación.'
				]
			},
			{
				question: '¿Puedo trabajar en equipo?',
				answer: [
					'Sí. Los planes Team y Agency incluyen miembros del equipo ilimitados, niveles de acceso y aprobación de contenido, para que una publicación pueda esperar una revisión antes de salir.'
				]
			},
			{
				question: '¿Cuánto cuesta PostMovo?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
