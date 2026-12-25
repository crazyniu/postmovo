import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{trial}` and `{year}` are filled in by the page.
// "Features" is "Funcionalidades" and "Resources" is "Recursos" everywhere, so the two menus
// never share a word.
const shell: typeof en = {
	skipToContent: 'Pular para o conteúdo',
	// The button says the current language by its own name; this names the control for screen readers.
	language: 'Idioma',
	nav: {
		home: 'Página inicial do PostMovo',
		primary: 'Navegação principal',
		openMenu: 'Abrir menu',
		closeMenu: 'Fechar menu',
		login: 'Entrar',
		signup: 'Comece por {price}',
		pricing: 'Preços',
		menus: {
			features: 'Funcionalidades',
			integrations: 'Integrações',
			resources: 'Recursos'
		},
		features: {
			publish: {
				title: 'Publicar',
				text: 'Planeje e agende posts em um calendário de arrastar e soltar'
			},
			create: {
				title: 'Criar',
				text: 'Reúna ideias em um quadro e transforme em posts'
			},
			community: {
				title: 'Caixa de entrada',
				text: 'Responda os comentários dos seus canais em uma só caixa de entrada'
			},
			insights: {
				title: 'Analytics',
				text: 'Veja quais posts e canais funcionam melhor'
			},
			collaborate: {
				title: 'Colaborar',
				text: 'Convide sua equipe e aprove os posts antes de irem ao ar'
			},
			agents: {
				title: 'Agentes de IA',
				text: 'Deixe o Claude, o ChatGPT ou o Cursor agendar por você'
			},
			mcp: {
				title: 'Servidor MCP',
				text: 'Uma URL conecta qualquer cliente MCP'
			}
		},
		allFeatures: 'Ver todos os recursos',
		integrations: {
			channels: 'Canais',
			allChannels: 'Ver todos os canais',
			agents: 'Agentes de IA',
			allAgents: 'Ver todos os agentes de IA',
			developers: 'Desenvolvedores'
		},
		resources: {
			blog: {
				title: 'Blog',
				text: 'Guias sobre agendamento, agentes de IA e crescimento'
			},
			news: {
				title: 'Novidades',
				text: 'Novos canais e funcionalidades assim que são lançados'
			},
			docs: {
				title: 'Docs para desenvolvedores',
				text: 'Conecte o PostMovo aos seus agentes, scripts e apps'
			},
			mcpSetup: {
				title: 'Configuração do MCP',
				text: 'Guias passo a passo para cada cliente de IA'
			},
			support: {
				title: 'Suporte',
				text: 'Conta, cobrança e solicitações de canais'
			}
		}
	},
	footer: {
		ready: {
			title: 'Vamos começar?',
			// Each entry is one line.
			lines: [
				'Aumente sua presença nas redes sociais com o PostMovo.',
				'Agende, analise e interaja com seu público.'
			]
		},
		tagline: 'Agendador de redes sociais com agentes de IA para fundadores e pequenas equipes.',
		columns: {
			features: 'Funcionalidades',
			channels: 'Canais',
			agents: 'Agentes de IA',
			resources: 'Recursos',
			company: 'Empresa'
		},
		links: {
			blog: 'Blog',
			news: 'Novidades',
			docs: 'Documentação',
			n8n: 'Node do n8n',
			sdk: 'SDK para TypeScript',
			pricing: 'Preços',
			contact: 'Contato',
			terms: 'Termos de serviço',
			privacy: 'Política de privacidade',
			refunds: 'Reembolsos',
			dataDeletion: 'Exclusão de dados'
		},
		rights: '© {year} PostMovo. Todos os direitos reservados.'
	},
	cta: {
		title: 'Vamos começar?',
		text: 'Conecte seus canais e agende seu primeiro post em minutos. Os primeiros {trial} dias são grátis.',
		button: 'Comece por {price}'
	}
};

export default shell;
