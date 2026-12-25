import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{trial}` and `{year}` are filled in by the page.
const shell: typeof en = {
	skipToContent: 'Saltar al contenido',
	// The button says the current language by its own name; this names the control for screen readers.
	language: 'Idioma',
	nav: {
		home: 'Inicio de PostMovo',
		primary: 'Navegación principal',
		openMenu: 'Abrir menú',
		closeMenu: 'Cerrar menú',
		login: 'Iniciar sesión',
		signup: 'Empieza por {price}',
		pricing: 'Precios',
		menus: {
			features: 'Funciones',
			integrations: 'Integraciones',
			resources: 'Recursos'
		},
		features: {
			publish: {
				title: 'Publicar',
				text: 'Planifica y programa publicaciones en un calendario con arrastrar y soltar'
			},
			create: {
				title: 'Crear',
				text: 'Reúne ideas en un tablero y conviértelas en publicaciones'
			},
			community: {
				title: 'Bandeja de entrada',
				text: 'Responde los comentarios de tus canales desde una sola bandeja'
			},
			insights: {
				title: 'Analíticas',
				text: 'Descubre qué publicaciones y canales funcionan mejor'
			},
			collaborate: {
				title: 'Colaborar',
				text: 'Invita a tu equipo y aprueba las publicaciones antes de que salgan'
			},
			agents: {
				title: 'Agentes de IA',
				text: 'Deja que Claude, ChatGPT o Cursor programen por ti'
			},
			mcp: {
				title: 'Servidor MCP',
				text: 'Una sola URL conecta cualquier cliente MCP'
			}
		},
		allFeatures: 'Ver todas las funciones',
		integrations: {
			channels: 'Canales',
			allChannels: 'Ver todos los canales',
			agents: 'Agentes de IA',
			allAgents: 'Ver todos los agentes de IA',
			developers: 'Desarrolladores'
		},
		resources: {
			blog: {
				title: 'Blog',
				text: 'Guías para programar publicaciones, usar agentes de IA y crecer'
			},
			news: {
				title: 'Novedades',
				text: 'Nuevos canales y funciones en cuanto se lanzan'
			},
			docs: {
				title: 'Docs para desarrolladores',
				text: 'Conecta PostMovo con tus agentes, scripts y aplicaciones'
			},
			mcpSetup: {
				title: 'Configurar MCP',
				text: 'Guías paso a paso para cada cliente de IA'
			},
			support: {
				title: 'Soporte',
				text: 'Cuenta, facturación y solicitudes de canales'
			}
		}
	},
	footer: {
		ready: {
			title: '¿Empezamos?',
			// Each entry is one line.
			lines: [
				'Haz crecer tu presencia en redes sociales con PostMovo.',
				'Programa, analiza y conecta con tu audiencia.'
			]
		},
		tagline:
			'Programador de redes sociales con agentes de IA, para emprendedores y equipos pequeños.',
		columns: {
			features: 'Funciones',
			channels: 'Canales',
			agents: 'Agentes de IA',
			resources: 'Recursos',
			company: 'Empresa'
		},
		links: {
			blog: 'Blog',
			news: 'Novedades',
			docs: 'Documentación',
			n8n: 'Nodo de n8n',
			sdk: 'SDK de TypeScript',
			pricing: 'Precios',
			contact: 'Contacto',
			terms: 'Términos del servicio',
			privacy: 'Política de privacidad',
			refunds: 'Reembolsos',
			dataDeletion: 'Eliminación de datos'
		},
		rights: '© {year} PostMovo. Todos los derechos reservados.'
	},
	cta: {
		title: '¿Empezamos?',
		text: 'Conecta tus canales y programa tu primera publicación en minutos. Los primeros {trial} días son gratis.',
		button: 'Empieza por {price}'
	}
};

export default shell;
