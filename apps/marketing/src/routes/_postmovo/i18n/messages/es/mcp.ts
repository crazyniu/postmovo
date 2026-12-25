import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'Servidor MCP de PostMovo',
		title: 'Servidor MCP de redes sociales para agentes de IA',
		bullets: [
			'Funciona con Claude, ChatGPT, Cursor, Codex y cualquier cliente MCP',
			'Programa y publica en {count} redes con solo pedirlo',
			'Un prompt y un inicio de sesión en el navegador. Sin clave de API'
		],
		cta: 'Empezar',
		docs: 'Leer la documentación',
		note: 'PostMovo MCP permite que los agentes de IA usen tu cuenta de PostMovo mediante el Model Context Protocol. Asegúrate de que siempre haya una persona supervisando. Consulta todas las [guías por agente de IA].'
	},
	what: {
		title: '¿Qué es un servidor MCP de redes sociales?',
		text: 'Un servidor MCP de redes sociales permite que un asistente de IA publique por ti. El de PostMovo ofrece tus canales, publicaciones, archivos, comentarios y cifras como herramientas, así que Claude, ChatGPT o Cursor pueden redactar, programar y publicar cuando se lo pidas.',
		ask: {
			title: 'Pídelo con tus palabras',
			text: 'Dile a tu IA qué publicar y cuándo. Lo escribe, lo programa y lo publica por ti.'
		},
		networks: {
			title: '{count} redes a la vez',
			text: 'Publica en YouTube, TikTok, Instagram, LinkedIn, X y más desde una sola conversación.'
		},
		connect: {
			title: 'Conecta una vez con un prompt',
			text: 'Sin instalaciones. Dale un prompt a ChatGPT, Claude, Cursor o Codex e inicia sesión.'
		},
		schedule: {
			title: 'Programa con antelación',
			text: 'Pide a tu IA que planifique una semana de contenido y elija las horas. PostMovo publica a su hora.'
		},
		results: {
			title: 'Resultados y comentarios',
			text: 'Tu IA puede leer las cifras de tus publicaciones y los comentarios de tu bandeja de entrada, y responderlos.'
		},
		account: {
			title: 'Todo queda en tu cuenta',
			text: 'La conexión inicia sesión con tu propia cuenta de PostMovo, para un espacio de trabajo o para todos.'
		}
	},
	tools: {
		title: '¿Qué puede hacer PostMovo MCP?',
		text: 'Estas son las herramientas que recibe tu IA. El acceso de solo lectura sirve para consultar; el acceso completo añade las herramientas que cambian publicaciones o llegan a una red.',
		tool: 'Herramienta',
		does: 'Qué hace',
		readOnly: 'Solo lectura',
		full: 'Acceso completo',
		yes: 'Sí',
		no: 'No',
		reference: 'Todas las descripciones están en la [referencia de herramientas].',
		list: {
			list_workspaces: 'Ver los espacios de trabajo que puedes usar',
			list_accounts: 'Ver tus canales conectados',
			list_posts: 'Buscar publicaciones por estado o fecha',
			get_post: 'Leer una publicación y sus variantes',
			validate_post: 'Comprobar una publicación con las reglas de cada red',
			suggest_next_slot: 'Encontrar el siguiente horario libre',
			get_post_metrics: 'Leer las cifras de una publicación',
			list_inbox: 'Leer los comentarios de tu bandeja de entrada',
			create_post: 'Guardar un borrador nuevo',
			set_post_variants: 'Escribir una versión para cada canal',
			upload_media_from_url: 'Adjuntar archivos desde un enlace',
			add_post_to_queue: 'Añadir una publicación a la cola de un canal',
			schedule_post: 'Programar una publicación a una hora concreta',
			publish_post_now: 'Publicar al momento',
			retry_failed_variants: 'Reintentar las variantes que rechazó una red',
			reply_to_comment: 'Responder a un comentario',
			pause_channel_queue: 'Pausar la cola de un canal'
		}
	},
	connect: {
		title: '¿Cómo conecto un agente de IA al servidor MCP de PostMovo?',
		text: 'Pega un prompt, inicia sesión y pide lo que necesites. Se hace en unos minutos.',
		promptTitle: 'Dale este prompt a tu agente',
		promptText: 'El mismo prompt para todos los agentes. No contiene ningún secreto.',
		promptLabel: 'Prompt de configuración',
		linkText: '¿Tu cliente solo pide una dirección? Pega este enlace.',
		linkLabel: 'Enlace MCP de PostMovo',
		signInTitle: 'Inicia sesión y permite el acceso',
		signInText:
			'Tu cliente abre el inicio de sesión de PostMovo en el navegador. Elige el espacio de trabajo, pulsa «Permitir acceso» y pide «muéstrame mis canales conectados» para comprobar la conexión.',
		points: [
			'Sin clave de API que copiar',
			'Un espacio de trabajo o todos',
			'Revócalo desde PostMovo cuando quieras'
		],
		steps: [
			'Copia el prompt de configuración.',
			'Pégalo en tu agente. Añade el servidor o te indica dónde hacer clic.',
			'Inicia sesión en PostMovo cuando el cliente lo pida y permite el acceso.',
			'Pide a tu agente que publique. Empieza con borradores.'
		],
		setUp: 'Configurar {name}',
		taglines: {
			claude:
				'Planifica y programa publicaciones pidiéndoselo a Claude en la web, el ordenador o el móvil.',
			chatgpt: 'Redacta, programa y publica desde una conversación de ChatGPT.',
			cursor: 'Anuncia lo que acabas de lanzar desde el mismo editor en el que lo creaste.'
		}
	},
	clients: {
		title: 'Instalación por cliente',
		text: 'La mayoría de los clientes usan el mismo enlace. Cada guía incluye los pasos exactos y qué hacer si no se conecta.',
		client: 'Cliente',
		where: 'Dónde se añade',
		setup: 'Configuración',
		guide: 'Guía de {name}',
		guidesTitle: 'Guías de configuración por agente',
		surfaces: {
			chatgpt: 'Conector personalizado en ChatGPT',
			claude: 'Conector personalizado para web, ordenador y móvil',
			codex: 'MCP remoto en config.toml',
			'claude-code': 'Un comando en la terminal',
			cursor: 'mcp.json en Cursor',
			'gemini-cli': 'settings.json en Gemini CLI',
			'github-copilot': 'Servidor MCP en VS Code',
			'vs-code': 'MCP: Add Server',
			grok: 'Conector personalizado o Grok Build CLI',
			'grok-bot': 'Skill para la API HTTP',
			openclaw: 'openclaw mcp',
			hermes: 'Servidor MCP con OAuth',
			opencode: 'opencode.json',
			perplexity: 'Conector remoto',
			devin: 'MCP Marketplace',
			antigravity: 'Puente local'
		}
	},
	cli: {
		title: '¿Tu agente no es compatible con MCP?',
		text: 'Cualquier agente que ejecute comandos de shell puede usar la CLI de PostMovo. Todos los comandos pueden devolver JSON, así que el agente lee los resultados en vez de adivinar. Los bots y tus propias aplicaciones pueden usar la API.',
		cliDocs: 'Documentación de la CLI',
		apiDocs: 'Documentación de la API',
		agents: 'Todos los agentes de IA'
	},
	orbit: {
		title: 'Un enlace MCP para todos tus canales',
		text: 'Conecta tus cuentas una vez en PostMovo. Después, cualquier cliente MCP puede publicar en ellas y PostMovo publica a la hora que fijes.'
	},
	security: {
		title: '¿Es seguro el servidor MCP de PostMovo?',
		text: 'Tu IA trabaja dentro de tu cuenta de PostMovo, con el acceso que apruebes.',
		oauth: {
			title: 'Inicio de sesión con OAuth, sin clave de API',
			text: 'Tu cliente abre el inicio de sesión de PostMovo en el navegador. No se pega ninguna clave ni contraseña en un chat.'
		},
		access: {
			title: 'Solo lectura o acceso completo',
			text: 'Tu cliente solicita mcp:read para consultar la programación y los resultados, o mcp:full para crear, programar y publicar. La página de inicio de sesión indica cuál.'
		},
		channels: {
			title: 'Solo tus canales conectados',
			text: 'Tu IA solo llega a los canales conectados en tu espacio de trabajo de PostMovo, dentro de las reglas de cada red.'
		},
		revoke: {
			title: 'Revócalo cuando quieras',
			text: 'Quita el acceso de un cliente desde PostMovo en cualquier momento. Los borradores siguen en tu calendario para que los revises.'
		}
	},
	chats: {
		title: '¿Qué puedes pedirle a tu IA?',
		text: 'Todo lo que le pedirías a la persona de tu equipo que lleva las redes sociales. Estos son algunos ejemplos.',
		claude: {
			prompt:
				'Muéstrame mis canales conectados y redacta para cada uno un borrador que anuncie nuestra nueva función.',
			reply:
				'Tienes conectados YouTube, TikTok e Instagram. He guardado tres borradores, uno por canal, para que los revises.',
			done: 'Guardado como borradores en PostMovo'
		},
		chatgpt: {
			prompt: 'Programa los tres vídeos de esta semana en YouTube, uno al día a las 10:00.',
			reply:
				'Listo. Lunes, martes y miércoles a las 10:00 quedan reservados en YouTube. Aprueba los vídeos en PostMovo, por favor.',
			done: 'Programado en PostMovo'
		},
		cursor: {
			prompt:
				'¿Qué publicación de la semana pasada tuvo más visualizaciones? Responde a sus comentarios nuevos.',
			reply:
				'Tu vídeo de lanzamiento fue el más visto. He respondido a los dos comentarios nuevos que preguntaban por el precio.',
			done: 'Respondido en PostMovo'
		}
	},
	platforms: {
		title: '¿En qué plataformas puede publicar mi IA?',
		text: 'En todas las redes compatibles con PostMovo, {count} en total.',
		availableNow: '(ya disponible)',
		open: '{live} de ellas están abiertas hoy; las demás se abrirán cuando cada red apruebe nuestra aplicación.',
		youtube:
			'En YouTube, cada vídeo y cada respuesta a un comentario espera hasta que lo apruebes en PostMovo.',
		approval: 'Cómo funciona la aprobación'
	},
	copy: {
		copy: 'Copiar',
		copied: 'Copiado',
		aria: 'Copiar: {label}'
	},
	faq: {
		title: 'Preguntas frecuentes',
		items: [
			{
				question: '¿Qué es un servidor MCP?',
				answer: [
					'El Model Context Protocol es la forma estándar de conectar los asistentes de IA con las aplicaciones. Un servidor MCP ofrece las acciones de una aplicación como herramientas que el asistente puede usar. El de PostMovo ofrece tus canales, publicaciones, archivos, comentarios y cifras.'
				]
			},
			{
				question: '¿El enlace MCP es secreto?',
				answer: [
					'No. {mcpUrl} es igual para todo el mundo. El acceso depende de que inicies sesión en tu cuenta de PostMovo, no del enlace.'
				]
			},
			{
				question: '¿Qué acceso obtiene mi asistente?',
				answer: [
					'La página de inicio de sesión lo muestra antes de que lo permitas: solo lectura (mcp:read) para consultar la programación y los resultados, o acceso completo (mcp:full) para crear, programar y publicar. Un cliente que no pide ninguno obtiene acceso completo, así que indica mcp:read en su configuración si solo debe consultar. Puedes limitar la conexión a un espacio de trabajo y revocarla desde PostMovo en cualquier momento.'
				]
			},
			{
				question: '¿Mi asistente puede publicar en YouTube?',
				answer: [
					'Sí. Escribe el título y la descripción, añade el vídeo y lo programa como en cualquier otra red. Después PostMovo te pide que apruebes el vídeo, porque las normas de YouTube exigen tu aprobación en cada subida, y lo publica a su hora.',
					'Lo mismo ocurre con la respuesta a un comentario: espera hasta que la envíes en PostMovo.'
				]
			},
			{
				question: 'Mi cliente pide un ID de cliente de OAuth. ¿Qué escribo?',
				answer: [
					'Vale cualquier nombre: por ejemplo, escribe ChatGPT en ChatGPT y deja el secreto vacío. Claude, Cursor, VS Code y Gemini CLI se registran solos.'
				]
			},
			{
				question: '¿Cuánto cuesta?',
				answer: ['El servidor MCP no tiene coste aparte y funciona en todos los planes. {pricing}']
			}
		]
	},
	cta: {
		title: 'Deja que tu IA lleve tus redes sociales',
		text: 'Añade el enlace MCP de PostMovo a tu asistente y publica en todas partes con solo pedirlo.',
		primary: 'Empezar',
		secondary: 'Ver precios'
	}
};

export default mcp;
