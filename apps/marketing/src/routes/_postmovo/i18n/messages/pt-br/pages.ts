import type en from '../en/pages';

// Browser-tab and search texts for the feature and channel pages, and the words for what each
// channel publishes. Filled in by the page: `{count}` (how many networks), `{name}` (a channel's
// name), `{trial}` (how many days are free), `{formats}` (from `formats.*.title`) and
// `{formatsText}` (from `formats.*.text`). `{formats}` starts with a capital, so it only follows a
// colon or opens a sentence; `{formatsText}` goes inside a sentence, before "no {name}".
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: 'Início',
	features: {
		publish: {
			title: 'Calendário e agendador de posts para redes sociais - PostMovo',
			description:
				'Planeje a semana de posts em um calendário de arrastar e soltar, dê a cada canal sua fila e seus horários e publique em todas as redes em um só lugar.'
		},
		create: {
			title: 'Quadro de ideias de conteúdo para redes sociais - PostMovo',
			description:
				'Salve ideias de posts em um quadro, organize com tags, reutilize modelos e transforme as melhores em uma versão para cada canal quando chegar a hora.'
		},
		community: {
			title: 'Caixa de entrada de comentários das redes sociais - PostMovo',
			description:
				'Leia e responda os comentários dos seus canais em uma só caixa de entrada, com respostas salvas para as perguntas de toda semana. Nenhuma pergunta espera dias.'
		},
		insights: {
			title: 'Análises e relatórios de redes sociais - PostMovo',
			description:
				'Veja visualizações, engajamento, seguidores e tempo de exibição dos canais, ordene os posts para ver o que funcionou e exporte um relatório em PDF ou Markdown.'
		},
		collaborate: {
			title: 'Colaboração e aprovações em redes sociais - PostMovo',
			description:
				'Convide sua equipe, defina quem escreve e quem aprova e revise cada post antes de ele ir ao ar, em um só espaço de trabalho compartilhado.'
		}
	},
	featuresIndex: {
		title: 'Ferramenta de gestão de redes sociais - PostMovo',
		description:
			'Tudo o que o PostMovo faz: calendário de conteúdo, quadro de ideias, caixa de comentários, análises e relatórios, aprovações, agentes de IA e API.'
	},
	// The page that lists every channel.
	channels: {
		title: 'Poste em {count} redes sociais de uma vez - PostMovo',
		description:
			'Escreva um post, adapte para cada rede e agende em todas de uma vez: YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram e outras.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'Servidor MCP de redes sociais para IA - PostMovo',
		description:
			'Com o servidor MCP do PostMovo, Claude, ChatGPT, Cursor, Codex e qualquer cliente MCP agendam e publicam posts. Cole uma URL e faça login, sem chave de API.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: 'Agendador do {name}: {formats} - PostMovo',
		titleShort: 'Agendador do {name}, {trial} dias grátis - PostMovo',
		description:
			'Agende {formatsText} no {name} em um só calendário e deixe seu agente de IA criar os rascunhos. {trial} dias grátis.',
		descriptionWithInsights:
			'Agende {formatsText} no {name} em um só calendário, com seu agente de IA, e veja o que funciona. {trial} dias grátis.'
	},
	// What each channel publishes. `title` is a label or follows a colon; `text` sits inside a
	// sentence ("Agende vídeos e Shorts no YouTube em massa"). Reels, Stories, Shorts and Pins keep
	// their capital, as the networks write them in Portuguese.
	formats: {
		facebook: { title: 'Posts, Reels e Stories', text: 'posts, Reels e Stories' },
		instagram: {
			title: 'Posts, Reels, carrosséis e Stories',
			text: 'posts, Reels, carrosséis e Stories'
		},
		threads: { title: 'Posts, threads e carrosséis', text: 'posts, threads e carrosséis' },
		linkedin: { title: 'Posts, documentos e enquetes', text: 'posts, documentos e enquetes' },
		bluesky: { title: 'Posts, threads e vídeos', text: 'posts, threads e vídeos' },
		x: { title: 'Posts, threads e enquetes', text: 'posts, threads e enquetes' },
		tiktok: { title: 'Vídeos e carrosséis de fotos', text: 'vídeos e carrosséis de fotos' },
		youtube: { title: 'Vídeos e Shorts', text: 'vídeos e Shorts' },
		googlebusiness: {
			title: 'Atualizações, ofertas e eventos',
			text: 'atualizações, ofertas e eventos'
		},
		pinterest: { title: 'Pins e Pins de vídeo', text: 'Pins e Pins de vídeo' },
		mastodon: { title: 'Posts e threads', text: 'posts e threads' },
		discord: { title: 'Anúncios de canal', text: 'anúncios de canal' },
		telegram: { title: 'Posts de canal', text: 'posts de canal' },
		slack: { title: 'Mensagens de canal', text: 'mensagens de canal' },
		tumblr: { title: 'Textos, fotos e vídeos', text: 'textos, fotos e vídeos' },
		wordpress: { title: 'Posts de blog', text: 'posts de blog' },
		devto: { title: 'Artigos', text: 'artigos' },
		nostr: { title: 'Notas e fotos', text: 'notas e fotos' },
		twitch: { title: 'Mensagens de chat', text: 'mensagens de chat' },
		kick: { title: 'Mensagens de chat', text: 'mensagens de chat' },
		dribbble: { title: 'Shots', text: 'Shots' },
		whop: { title: 'Posts de fórum', text: 'posts de fórum' },
		listmonk: { title: 'Newsletters por e-mail', text: 'newsletters por e-mail' },
		pixelfed: { title: 'Fotos e álbuns', text: 'fotos e álbuns' },
		peertube: { title: 'Vídeos', text: 'vídeos' },
		lemmy: { title: 'Discussões, links e imagens', text: 'discussões, links e imagens' },
		piefed: { title: 'Discussões, links e imagens', text: 'discussões, links e imagens' }
	}
};

export default pages;
