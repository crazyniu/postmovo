import type en from '../en/pages';

// Browser-tab and search-result texts of the feature and channel pages, and the words for what
// each channel publishes. `{count}`, `{name}`, `{trial}`, `{formats}` (as written under
// `formats.*.title`) and `{formatsText}` (as written under `formats.*.text`) are filled in by the
// page. `{formats}` always follows a colon or starts a sentence, so it keeps its capital;
// `{formatsText}` sits inside a sentence. No sentence refers back to the formats with a pronoun,
// because their gender differs from channel to channel.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: 'Inicio',
	features: {
		publish: {
			title: 'Calendario y programador de redes sociales - PostMovo',
			description:
				'Planifica la semana en un calendario con arrastrar y soltar, dale a cada canal su cola y sus horarios, y publica en todas las redes desde un solo lugar.'
		},
		create: {
			title: 'Tablero de ideas de contenido para redes sociales - PostMovo',
			description:
				'Guarda ideas de publicaciones en un tablero, etiquétalas, reutiliza plantillas y convierte las mejores en una versión para cada canal cuando quieras.'
		},
		community: {
			title: 'Bandeja de comentarios de redes sociales - PostMovo',
			description:
				'Lee y responde los comentarios de tus canales en una sola bandeja, con respuestas guardadas para las preguntas de cada semana. Ninguna pregunta espera días.'
		},
		insights: {
			title: 'Estadísticas e informes de redes sociales - PostMovo',
			description:
				'Mira visualizaciones, interacción, seguidores y tiempo de visualización de tus canales, descubre qué publicaciones funcionaron y exporta un informe en PDF.'
		},
		collaborate: {
			title: 'Colaboración y aprobaciones en redes sociales - PostMovo',
			description:
				'Invita a tu equipo, elige quién escribe y quién aprueba, y revisa cada publicación antes de que salga, en un espacio de trabajo compartido.'
		}
	},
	featuresIndex: {
		title: 'Herramienta de gestión de redes sociales - PostMovo',
		description:
			'Todo lo que hace PostMovo: calendario de contenido, tablero de ideas, bandeja de comentarios, analíticas e informes, aprobaciones, agentes de IA y API.'
	},
	// The page that lists every channel.
	channels: {
		title: 'Publica en {count} redes sociales a la vez - PostMovo',
		description:
			'Escribe una publicación, adáptala a cada red y prográmala en todas a la vez: YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram y más.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'Servidor MCP de redes sociales para IA - PostMovo',
		description:
			'Con el servidor MCP de PostMovo, Claude, ChatGPT, Cursor, Codex y cualquier cliente MCP programan y publican. Pega una URL e inicia sesión, sin clave de API.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: 'Programador de {name}: {formats} - PostMovo',
		titleShort: 'Programador de {name}, {trial} días gratis - PostMovo',
		description:
			'Programa {formatsText} de {name} desde un solo calendario y deja los borradores a tu agente de IA. {trial} días gratis.',
		descriptionWithInsights:
			'Programa {formatsText} de {name} en un solo calendario, con tu agente de IA, y mira qué funciona. {trial} días gratis.'
	},
	// What each channel publishes. `title` stands alone as a label or follows a colon; `text` sits
	// inside a sentence ("Programa videos y Shorts de YouTube en bloque"). Reels, Shorts and Pines
	// are the networks' own names and keep their capital; "e" replaces "y" before "hilos" and
	// "historias".
	formats: {
		facebook: {
			title: 'Publicaciones, Reels e historias',
			text: 'publicaciones, Reels e historias'
		},
		instagram: {
			title: 'Publicaciones, Reels, carruseles e historias',
			text: 'publicaciones, Reels, carruseles e historias'
		},
		threads: {
			title: 'Publicaciones, hilos y carruseles',
			text: 'publicaciones, hilos y carruseles'
		},
		linkedin: {
			title: 'Publicaciones, documentos y encuestas',
			text: 'publicaciones, documentos y encuestas'
		},
		bluesky: { title: 'Publicaciones, hilos y videos', text: 'publicaciones, hilos y videos' },
		x: { title: 'Publicaciones, hilos y encuestas', text: 'publicaciones, hilos y encuestas' },
		tiktok: { title: 'Videos y carruseles de fotos', text: 'videos y carruseles de fotos' },
		youtube: { title: 'Videos y Shorts', text: 'videos y Shorts' },
		googlebusiness: { title: 'Novedades, ofertas y eventos', text: 'novedades, ofertas y eventos' },
		pinterest: { title: 'Pines y Pines de video', text: 'Pines y Pines de video' },
		mastodon: { title: 'Publicaciones e hilos', text: 'publicaciones e hilos' },
		discord: { title: 'Anuncios en canales', text: 'anuncios en canales' },
		telegram: { title: 'Publicaciones en canales', text: 'publicaciones en canales' },
		slack: { title: 'Mensajes en canales', text: 'mensajes en canales' },
		tumblr: { title: 'Textos, fotos y videos', text: 'textos, fotos y videos' },
		wordpress: { title: 'Entradas de blog', text: 'entradas de blog' },
		devto: { title: 'Artículos', text: 'artículos' },
		nostr: { title: 'Notas y fotos', text: 'notas y fotos' },
		twitch: { title: 'Mensajes de chat', text: 'mensajes de chat' },
		kick: { title: 'Mensajes de chat', text: 'mensajes de chat' },
		dribbble: { title: 'Shots', text: 'Shots' },
		whop: { title: 'Publicaciones en foros', text: 'publicaciones en foros' },
		listmonk: { title: 'Boletines por correo', text: 'boletines por correo' },
		pixelfed: { title: 'Fotos y álbumes', text: 'fotos y álbumes' },
		peertube: { title: 'Videos', text: 'videos' },
		lemmy: { title: 'Debates, enlaces e imágenes', text: 'debates, enlaces e imágenes' },
		piefed: { title: 'Debates, enlaces e imágenes', text: 'debates, enlaces e imágenes' }
	}
};

export default pages;
