import type en from '../en/pages';

// Browser-tab and search-result texts of the feature and channel pages, and the words for what
// each channel publishes. `{count}`, `{name}`, `{free}`, `{formats}` (as written under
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
				'Mira visualizaciones, interacción, seguidores y tiempo de visualización de tus canales, ordena las publicaciones para ver cuáles funcionaron y exporta un informe en PDF o Markdown.'
		},
		collaborate: {
			title: 'Colaboración y aprobaciones en redes sociales - PostMovo',
			description:
				'Invita a tu equipo, elige quién escribe y quién aprueba, y revisa cada publicación antes de que salga, en un espacio de trabajo compartido.'
		}
	},
	// The page that lists every channel.
	channels: {
		title: 'Programa publicaciones en {count} redes sociales desde un calendario - PostMovo',
		description:
			'Programa publicaciones y videos en YouTube, TikTok, Instagram, Facebook, LinkedIn, X, Threads, Pinterest y más desde un solo calendario.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: 'Programador de {name}: {formats} - PostMovo',
		description:
			'Programa {formatsText} de {name} desde un solo calendario y deja los borradores a tu agente de IA. Gratis hasta {free} canales.',
		descriptionWithInsights:
			'Programa {formatsText} de {name} desde un solo calendario, deja los borradores a tu agente de IA y mira qué funcionó en Estadísticas. Gratis hasta {free} canales.'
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
		telegram: { title: 'Publicaciones en canales', text: 'publicaciones en canales' }
	}
};

export default pages;
