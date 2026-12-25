import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'Preços do PostMovo: a partir de {price} ao mês para {essentialsChannels} canais',
		description:
			'O Essentials custa {essentials} ao mês para {essentialsChannels} canais, o Team {team} para {teamChannels} e o Agency {agency} para {agencyChannels}. Os primeiros {trial} dias são grátis, e o plano anual economiza {months} meses.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'Os planos começam em {price} ao mês, ou {yearly} ao ano, para {essentialsChannels} canais. Os primeiros {trial} dias de qualquer plano são grátis.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'Um [preço fixo] para todos os seus canais',
		text: 'Escolha o plano com canais suficientes. Todas as redes, a fila e os agentes de IA estão em todos eles, e os primeiros {trial} dias são grátis.'
	},
	controls: {
		plans: 'Planos',
		channels: '{count} canais',
		billing: 'Frequência de cobrança',
		monthly: 'Mensal',
		yearly: 'Anual',
		save: 'Economize {months} meses'
	},
	plans: {
		recommended: 'Recomendado',
		perMonth: '/mês',
		billedYearly: '{total} cobrados anualmente',
		billedMonthly: 'cobrança mensal',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} no plano {plan}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'Os planos pagos abrem em breve. Até lá, uma conta nova é grátis para {free} canais e pode testar o Team por {trial} dias, sem cartão.',
		note: 'Criar a conta, conectar canais e escrever posts é grátis e não pede cartão. Você escolhe um plano quando seu primeiro post for ao ar.',
		essentials: {
			name: 'Essentials',
			tagline: 'Para uma pessoa que publica em alguns canais.',
			listLabel: 'Inclui:',
			features: [
				'{essentialsChannels} canais',
				'Todas as redes, incluindo o X',
				'Posts e threads agendados sem limite',
				'{essentialsPosts} posts por mês no X',
				'Ideias sem limite',
				'Analytics',
				'Caixa de entrada para comentários',
				'API, MCP e CLI com {essentialsKeys} chaves de API',
				'{essentialsStorage} de mídia',
				'1 usuário'
			],
			cta: 'Começar'
		},
		team: {
			name: 'Team',
			tagline: 'Para equipes que planejam, revisam e publicam juntas.',
			listLabel: 'Tudo do Essentials, mais:',
			features: [
				'{teamChannels} canais',
				'Membros de equipe ilimitados',
				'Níveis de acesso',
				'Aprovação de conteúdo',
				'Vários espaços de trabalho',
				'{teamPosts} posts por mês no X',
				'{teamKeys} chaves de API e mais requisições',
				'{teamStorage} de mídia'
			],
			cta: 'Começar'
		},
		agency: {
			name: 'Agency',
			tagline: 'Para agências e marcas com muitos canais.',
			listLabel: 'Tudo do Team, mais:',
			features: [
				'{agencyChannels} canais',
				'{agencyPosts} posts por mês no X',
				'{agencyKeys} chaves de API e o máximo de requisições',
				'{agencyStorage} de mídia'
			],
			cta: 'Começar'
		}
	},
	compare: {
		title: 'Compare o que cada plano inclui',
		lede: 'Todas as redes, os agentes de IA, a API, a caixa de entrada e o Analytics estão em todos os planos. O que muda são os canais, as pessoas e os espaços de trabalho.',
		feature: 'Funcionalidade',
		from: '{price} ao mês',
		included: 'Incluído',
		notIncluded: 'Não incluído',
		values: {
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
					networks: 'Todas as redes, incluindo o X',
					posts: 'Posts e threads agendados',
					xPosts: 'Posts por mês no X',
					calendar: 'Calendário com arrastar e soltar',
					queue: 'Fila e horários de publicação para cada canal',
					versions: 'Uma versão de cada post para cada canal',
					firstComment: 'Agendamento do primeiro comentário',
					shortLinks: 'Links curtos com rastreamento de cliques',
					groups: 'Grupos de canais',
					media: 'Espaço para mídia'
				}
			},
			community: {
				name: 'Caixa de entrada',
				rows: {
					inbox: 'Responda comentários em uma só caixa de entrada',
					xReplies: 'Respostas lidas por mês no X',
					savedReplies: 'Respostas salvas',
					score: 'Pontuação de comentários'
				}
			},
			insights: {
				name: 'Analytics',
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
					apiRequests: 'Requisições de API por mês, com todos os canais conectados',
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
					'Criar a conta, conectar canais e escrever posts não custa nada. Publicar é grátis nos primeiros {trial} dias; depois, os planos começam em {price} ao mês para {essentialsChannels} canais.'
				]
			},
			{
				question: 'Tem teste grátis?',
				answer: [
					'Sim, os primeiros {trial} dias de qualquer plano são grátis. Você informa o cartão ao escolher o plano, nada é cobrado nesse dia, e avisamos por e-mail antes do primeiro pagamento. Se cancelar antes, não paga nada.'
				]
			},
			{
				question: 'O que conta como um canal?',
				answer: [
					'Cada conta em que você publica: um canal do YouTube, uma conta do TikTok, uma Página do Facebook. Três canais do YouTube contam como três.'
				]
			},
			{
				question: 'De qual plano eu preciso?',
				answer: [
					'O Essentials é para uma pessoa com até {essentialsChannels} canais. O Team adiciona membros de equipe ilimitados, níveis de acesso, aprovação de conteúdo e vários espaços de trabalho, com {teamChannels} canais. O Agency oferece o mesmo para até {agencyChannels} canais.'
				]
			},
			{
				question: 'E se eu precisar de mais canais?',
				answer: [
					'Mude para o próximo plano em Configurações quando quiser. Você paga só a diferença pelo resto do período.'
				]
			},
			{
				question: 'Posso trocar de canais depois?',
				answer: [
					'Sim. Desconecte um e conecte outro quando quiser. Só contam os canais conectados ao mesmo tempo.'
				]
			},
			{
				question: 'Existe limite de posts?',
				answer: [
					'Só no X, porque o X cobra por cada post. Lá, o Essentials inclui {essentialsPosts} por mês, o Team {teamPosts} e o Agency {agencyPosts}; o teste inclui {trialPosts}. O X cobra mais por posts com link, então eles são vendidos em pacote: {linkPrice} por {linkPosts}.'
				]
			},
			{
				question: 'Os agentes de IA estão incluídos?',
				answer: [
					'Sim, em todos os planos. O servidor MCP, a CLI e a API não têm cobrança à parte, então o Claude, o ChatGPT ou qualquer agente pode agendar por você.'
				]
			},
			{
				question: 'Devo pagar por mês ou por ano?',
				answer: [
					'Como preferir. Na cobrança anual, você paga {paid} meses e usa o ano inteiro: o Essentials sai por {yearly} ao ano.'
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
