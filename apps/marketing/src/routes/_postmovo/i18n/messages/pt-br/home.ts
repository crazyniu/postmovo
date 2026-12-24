import type en from '../en/home';

// Home page texts. `{count}`, `{free}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page.
const home: typeof en = {
	meta: {
		title: 'Agendar posts nas redes sociais grátis - PostMovo',
		description:
			'Agende posts e vídeos em {count} redes sociais a partir de um só calendário, por conta própria ou pelo ChatGPT e pelo Claude. Grátis para até {free} canais.'
	},
	hero: {
		title: 'Agende e publique nas suas redes sociais [em um só lugar]',
		sub: 'Escreva um post uma vez, coloque na fila para {count} redes, responda comentários e veja o que funciona. Faça você mesmo ou deixe o ChatGPT ou o Claude fazer por você.',
		cta: 'Comece grátis',
		note: 'Grátis para até {free} canais',
		channelsLabel: 'Canais compatíveis'
	},
	film: {
		watch: 'Ver o vídeo',
		title: 'PostMovo em {seconds} segundos',
		description:
			'Um vídeo curto sem narração: escreva um post uma vez, ajuste para cada rede, planeje a semana no calendário, peça a um assistente de IA, responda comentários e veja o que funcionou.'
	},
	core: {
		heading: 'Principais funcionalidades',
		learnMore: 'Saiba mais',
		publish: {
			label: 'Publicar',
			title: 'Planeje a semana e publique na hora marcada',
			text: 'Veja todos os posts em um só calendário. Dê a cada canal sua própria fila e seus horários de publicação, e o PostMovo publica na hora certa.'
		},
		create: {
			label: 'Criar',
			title: 'Guarde todas as ideias e transforme as melhores em posts',
			text: 'Salve as ideias assim que elas surgirem, organize com tags e transforme em posts quando chegar a hora.'
		},
		community: {
			label: 'Comunidade',
			title: 'Responda comentários em um só lugar',
			text: 'Leia e responda os comentários dos seus canais em uma única lista, com respostas salvas para as perguntas que chegam toda semana.'
		},
		insights: {
			label: 'Análises',
			title: 'Veja o que funciona',
			text: 'Acompanhe o desempenho dos seus canais e posts, descubra o que deu certo e exporte um relatório quando precisar.'
		}
	},
	more: {
		heading: 'E tem mais',
		collaborate: {
			title: 'Colaborar',
			text: 'Reúna sua equipe em um só espaço de trabalho, cada pessoa com sua função, e deixe os posts aguardando aprovação antes de irem ao ar.'
		},
		agents: {
			title: 'Assistentes de IA',
			text: 'Conecte o ChatGPT, o Claude, o Cursor e outros assistentes. Eles criam rascunhos e agendam posts no seu espaço de trabalho.'
		},
		api: {
			title: 'API e automação',
			text: 'API REST, webhooks, SDK para TypeScript, CLI e um node do n8n para tudo o que você quiser automatizar.'
		}
	},
	channels: {
		title: 'Conecte seus canais'
	},
	assistant: {
		eyebrow: 'MCP · API · Agentes',
		title: 'Planeje e publique [pelo seu assistente de IA]',
		text: 'Conecte o PostMovo ao ChatGPT ou ao Claude e cuide das suas publicações em uma conversa. Ao conectar, você permite o acesso a um espaço de trabalho ou a todos.',
		askLabel: 'Pergunte:',
		ask: '“Quais foram meus melhores posts deste mês?” Seu assistente busca os números no PostMovo.',
		planLabel: 'Planeje:',
		plan: 'Transforme o que funcionou nos posts da semana que vem.',
		postLabel: 'Publique:',
		post: 'Os posts entram na sua fila, nos horários que você definiu.',
		learnMore: 'Saiba mais',
		docs: 'Leia a documentação',
		chatPrompt:
			'Agende os três vídeos desta semana no TikTok, no Instagram e no Facebook, um por dia, às 18h.',
		chatReply:
			'Pronto. Encontrei seus três vídeos, escrevi uma legenda para cada rede e coloquei tudo na fila para segunda, quarta e sexta, às 18h.',
		chatDone: 'Agendado no PostMovo'
	},
	youtube: {
		title: 'Todo envio ao YouTube precisa da sua aprovação',
		text: 'O PostMovo usa o YouTube API Services para publicar seus vídeos e mostrar os comentários e os números deles. Um vídeo só vai ao ar quando você decide.',
		approve: {
			title: 'Você aprova cada vídeo',
			text: 'Você entra no PostMovo, confere o post e o agenda ou publica. Sem essa etapa, nada vai para o YouTube.'
		},
		drafts: {
			title: 'Assistentes de IA e aplicativos só preparam rascunhos',
			text: 'O ChatGPT, o Claude, as chaves de API, a CLI, o n8n e outros aplicativos conectados não podem enviar nem agendar um vídeo do YouTube, nem responder a um comentário do YouTube.'
		},
		data: {
			title: 'Seus dados do YouTube ficam no PostMovo',
			text: 'Só você e sua equipe veem os dados do canal, os links dos vídeos, os comentários e os números do YouTube. Os aplicativos conectados nunca os recebem.'
		},
		privacy: 'Ler a política de privacidade',
		docs: 'Como funciona a aprovação'
	},
	resources: {
		eyebrow: 'Recursos',
		title: 'Aprenda, crie e receba ajuda',
		text: 'Guias para postar melhor, documentação para criar com o PostMovo e ajuda quando você precisar.'
	},
	facts: {
		eyebrow: 'Sem surpresas',
		title: 'Os números, logo de cara',
		text: 'O que o PostMovo cobre e quanto custa, antes de você se cadastrar.',
		button: 'Ver preços',
		networks: 'redes sociais para publicar',
		assistants: 'assistentes e agentes de IA que você pode conectar',
		free: 'canais no plano grátis',
		price: 'ao mês por canal, ou {yearly} na cobrança anual'
	},
	cta: {
		title: 'Coloque suas redes sociais [em dia]',
		note: 'Sem cartão. Grátis para até {free} canais.'
	},
	faq: {
		title: 'Perguntas frequentes',
		items: [
			{
				question: 'O que é o PostMovo?',
				answer: [
					'O PostMovo é um agendador de redes sociais. Você escreve um post uma vez, escolhe os canais, e ele publica cada um na hora marcada. Os comentários e os resultados voltam para o mesmo lugar.',
					'Você também pode deixar um assistente de IA, como o ChatGPT ou o Claude, planejar, escrever e agendar posts por você. Tudo aparece em um só calendário.'
				]
			},
			{
				question: 'Com quais redes sociais o PostMovo funciona?',
				answer: [
					'O PostMovo publica em {channels}.',
					'Você já pode conectar {live} delas, entre elas YouTube, Discord, Bluesky, Mastodon, Tumblr e WordPress. As outras serão liberadas conforme cada rede aprovar nosso aplicativo.'
				]
			},
			{
				question: 'Posso publicar o mesmo conteúdo em várias redes ao mesmo tempo?',
				answer: [
					'Sim. Escreva um post uma vez, escolha os canais, e o PostMovo cria uma versão para cada um. Assim você pode ajustar a legenda, a mídia ou as configurações de cada rede antes da publicação.'
				]
			},
			{
				question: 'Assistentes de IA como o ChatGPT ou o Claude podem publicar pelo PostMovo?',
				answer: [
					'Sim. Adicione uma URL de MCP ({mcpUrl}) ao seu assistente, entre no PostMovo e permita o acesso a um espaço de trabalho ou a todos. A partir daí, o assistente pode listar seus canais, criar rascunhos de posts, agendá-los e informar os resultados.',
					'Com o YouTube é diferente: o assistente só prepara um rascunho, e você aprova cada envio no PostMovo. Ele não vê seus comentários, números nem dados do canal do YouTube.'
				]
			},
			{
				question: 'O PostMovo tem API e webhooks?',
				answer: [
					'Sim. Toda conta inclui a API REST para posts, mídia e canais, webhooks para eventos de posts e canais, um SDK para TypeScript, uma CLI e um node do n8n.',
					'Para o YouTube, a API só prepara rascunhos, e você aprova cada envio no PostMovo.'
				]
			},
			{
				question: 'Que métricas o PostMovo mostra?',
				answer: [
					'Em Análises, você vê visualizações, engajamento, seguidores e mais de cada post e canal, com dados da API oficial de cada rede. Você pode exportar um relatório em PDF ou compartilhar um resumo como post.'
				]
			},
			{
				question: 'Posso trabalhar em equipe?',
				answer: [
					'Sim. O plano Team tem membros de equipe ilimitados, níveis de acesso e aprovação de conteúdo, para que um post possa aguardar revisão antes de ir ao ar.'
				]
			},
			{
				question: 'Quanto custa o PostMovo?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
