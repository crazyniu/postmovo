import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`). Prices arrive with their currency sign ("$5"), so never type a number or a
// sign next to one. Essentials and Team stay in English; the free plan is "Grátis".
const pricing: typeof en = {
	meta: {
		title: 'Preços do PostMovo: {free} canais grátis, depois {price} por canal',
		description:
			'O PostMovo é grátis para até {free} canais. Depois, o Essentials custa {essentials} e o Team {team} por canal ao mês. A cobrança anual economiza {months} meses.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'O PostMovo é grátis para até {free} canais. Os planos pagos começam em {price} por canal ao mês, ou {yearly} na cobrança anual.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '[Preços] que acompanham seus canais',
		text: 'Comece grátis com até {free} canais. Depois disso, você paga por canal conectado, e cada canal extra custa menos.'
	},
	controls: {
		plans: 'Planos',
		channelCount: 'Número de canais',
		fewer: 'Menos canais',
		more: 'Mais canais',
		oneChannel: '1 canal',
		channels: '{count} canais',
		billing: 'Frequência de cobrança',
		monthly: 'Mensal',
		yearly: 'Anual',
		save: 'Economize {months} meses'
	},
	plans: {
		recommended: 'Recomendado',
		freeSub: 'Até {free} canais',
		perMonth: '/mês',
		billedYearly: '{total} cobrados anualmente',
		billedMonthly: 'cobrança mensal',
		// Read by screen readers on each card's button: "Começar no plano Team".
		ctaLabel: '{cta} no plano {plan}',
		note: 'Toda conta começa no plano Grátis. Você pode testar o Team de graça por {trial} dias, sem cartão. Faça upgrade no app quando precisar de mais canais ou quiser trazer sua equipe.',
		free: {
			name: 'Grátis',
			tagline: 'Para começar e testar todos os canais que importam para você.',
			listLabel: 'Inclui:',
			features: [
				'Até {free} canais, sem o X',
				'Agendamento por calendário e fila',
				'{posts} posts agendados por canal',
				'1 thread agendada',
				'{ideas} ideias, além de tags e modelos',
				'Caixa de entrada da Comunidade',
				'Análises',
				'Agentes de IA via MCP',
				'API REST, CLI e SDK com 1 chave de API',
				'1 usuário'
			],
			cta: 'Comece grátis'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'Para criadores e empresas que publicam em mais canais.',
			listLabel: 'Tudo do Grátis, mais:',
			features: [
				'Todos os canais que você contratar',
				'Canais do X',
				'Posts agendados, threads e ideias sem limite',
				'Grupos de canais',
				'1 usuário',
				'{essentialsKeys} chaves de API e mais requisições'
			],
			cta: 'Começar'
		},
		team: {
			name: 'Team',
			tagline: 'Para equipes e agências que planejam, revisam e publicam juntas.',
			listLabel: 'Tudo do Essentials, mais:',
			features: [
				'Membros de equipe ilimitados',
				'Níveis de acesso',
				'Aprovação de conteúdo',
				'Vários espaços de trabalho',
				'{teamKeys} chaves de API e o máximo de requisições'
			],
			cta: 'Começar'
		}
	},
	volume: {
		title: 'Cada canal extra custa menos',
		text: 'Seus primeiros canais são cobrados pelo valor cheio. Passando de {first} canais, cada canal que você adiciona sai mais barato, e o preço médio por canal cai conforme você cresce. Os valores são por canal ao mês na cobrança mensal; a cobrança anual dá {months} meses de desconto.',
		channels: 'Canais',
		each: '{price} cada'
	},
	compare: {
		title: 'Compare o que cada plano inclui',
		lede: 'Agentes de IA, API, caixa de entrada e Análises estão em todos os planos. Os planos pagos adicionam canais, extras de publicação e trabalho em equipe.',
		feature: 'Funcionalidade',
		from: '{price} por canal ao mês',
		included: 'Incluído',
		notIncluded: 'Não incluído',
		values: {
			upTo: 'Até {free}',
			perChannel: 'Pague por canal',
			// Sits beside masculine and feminine rows (posts, threads, usuários): no gender to agree.
			unlimited: 'Sem limite',
			several: 'Vários'
		},
		groups: {
			create: {
				name: 'Criar',
				rows: {
					ideas: 'Quadro de ideias',
					tags: 'Tags',
					templates: 'Modelos de post',
					drafts: 'Rascunhos'
				}
			},
			publish: {
				name: 'Publicar',
				rows: {
					channels: 'Canais',
					xChannels: 'Canais do X',
					posts: 'Posts agendados por canal',
					threads: 'Threads agendadas',
					calendar: 'Calendário com arrastar e soltar',
					queue: 'Fila e horários de publicação para cada canal',
					versions: 'Uma versão de cada post para cada canal',
					firstComment: 'Agendamento do primeiro comentário',
					shortLinks: 'Links curtos com rastreamento de cliques',
					groups: 'Grupos de canais',
					media: 'Biblioteca de mídia'
				}
			},
			community: {
				name: 'Comunidade',
				rows: {
					inbox: 'Responda comentários em uma só caixa de entrada',
					savedReplies: 'Respostas salvas',
					score: 'Pontuação de comentários'
				}
			},
			insights: {
				name: 'Análises',
				rows: {
					insights: 'Análises de canais e posts',
					reports: 'Relatórios em PDF e Markdown',
					goal: 'Meta e sequência de publicações'
				}
			},
			collaborate: {
				name: 'Colaborar',
				rows: {
					users: 'Usuários',
					access: 'Níveis de acesso',
					approval: 'Aprovação de conteúdo',
					workspaces: 'Espaços de trabalho'
				}
			},
			agents: {
				name: 'Agentes de IA e desenvolvedores',
				rows: {
					mcp: 'Servidor MCP para Claude, ChatGPT, Cursor e outros',
					api: 'API REST e SDK para TypeScript',
					apiKeys: 'Chaves de API por pessoa',
					apiRequests: 'Requisições de API por mês para cada um dos 10 primeiros canais',
					cli: 'CLI e node do n8n',
					webhooks: 'Webhooks'
				}
			},
			support: {
				name: 'Suporte',
				rows: {
					email: 'Suporte por e-mail'
				}
			}
		}
	},
	faq: {
		title: 'Perguntas frequentes',
		items: [
			{
				question: 'O PostMovo é grátis?',
				answer: [
					'Sim. No plano Grátis, você conecta até {free} canais e agenda posts sem pagar nada. Os planos pagos começam em {price} por canal ao mês, ou {yearly} na cobrança anual.'
				]
			},
			{
				question: 'Tem teste grátis?',
				answer: [
					'Sim. Toda conta pode iniciar pelo app, uma única vez e sem cartão, um teste de {trial} dias do plano Team. Quando o teste termina, você volta para o Grátis: seus canais continuam conectados, e os que passarem dos {free} primeiros ficam bloqueados até você fazer upgrade.'
				]
			},
			{
				question: 'O que conta como um canal?',
				answer: [
					'Cada conta em que você publica: um canal do YouTube, uma conta do TikTok, uma Página do Facebook. Três canais do YouTube contam como três.'
				]
			},
			{
				question: 'Como o preço muda com mais canais?',
				answer: [
					'Os primeiros {first} canais são cobrados pelo valor cheio, e cada canal depois disso custa menos. A tabela desta página mostra o valor de cada faixa de canais.'
				]
			},
			{
				question: 'Devo pagar por mês ou por ano?',
				answer: [
					'Como preferir. Na cobrança anual, você paga {paid} meses e usa o ano inteiro: um canal do Essentials sai por {yearly} ao mês em vez de {price}.'
				]
			},
			{
				question: 'Qual é a diferença entre o Essentials e o Team?',
				answer: [
					'O Essentials é para uma pessoa. O Team adiciona membros de equipe ilimitados, níveis de acesso, aprovação de conteúdo e vários espaços de trabalho.'
				]
			},
			{
				question: 'Posso adicionar ou remover canais depois?',
				answer: [
					'Sim. Adicione ou remova canais do seu plano quando quiser, e o preço acompanha a quantidade.'
				]
			},
			{
				question: 'Os agentes de IA estão incluídos?',
				answer: [
					'Sim, em todos os planos, inclusive no Grátis. O servidor MCP, a CLI e a API não têm cobrança à parte, então o Claude, o ChatGPT ou qualquer agente pode agendar por você.'
				]
			},
			{
				question: 'Quem cuida dos impostos sobre vendas e do IVA?',
				answer: [
					'Os pagamentos são processados pelo nosso revendedor, que também cuida dos impostos sobre vendas e do IVA. Cancele quando quiser em Configurações.'
				]
			},
			{
				question: 'Vocês oferecem reembolso?',
				answer: ['Sim. A política de reembolso abaixo explica quando e como.']
			}
		]
	},
	refund: 'Leia a política de reembolso'
};

export default pricing;
