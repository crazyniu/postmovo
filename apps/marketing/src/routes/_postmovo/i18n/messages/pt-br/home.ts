import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page.
const home: typeof en = {
	meta: {
		title: 'Agendar posts nas redes sociais, {trial} dias grátis - PostMovo',
		description:
			'Agende posts e vídeos em {count} redes sociais a partir de um só calendário, por conta própria ou pelo ChatGPT e pelo Claude. {trial} dias grátis.'
	},
	hero: {
		title: 'Agende e publique nas suas redes sociais [em um só lugar]',
		sub: 'Escreva um post uma vez, coloque na fila para {count} redes, responda comentários e veja o que funciona. Faça você mesmo ou deixe o ChatGPT ou o Claude fazer por você.',
		cta: 'Comece grátis',
		note: 'Grátis nos primeiros {trial} dias',
		channelsLabel: 'Canais compatíveis'
	},
	film: {
		watch: 'Ver o vídeo',
		title: 'PostMovo em {seconds} segundos',
		description:
			'Um vídeo curto sem narração: escreva um post uma vez, ajuste para cada rede, publique em todas a partir de um calendário, deixe um assistente de IA planejar seus vídeos e responder aos comentários, faça o mesmo pelo celular, veja o que funcionou e rode tudo no seu próprio servidor.'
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
			label: 'Caixa de entrada',
			title: 'Responda comentários em um só lugar',
			text: 'Leia e responda os comentários dos seus canais em uma única lista, com respostas salvas para as perguntas que chegam toda semana.'
		},
		insights: {
			label: 'Analytics',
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
			'Agende os três Shorts desta semana no YouTube, no TikTok e no Instagram, um por dia, às 18h.',
		chatReply:
			'Pronto. Encontrei seus três vídeos, escrevi uma legenda para cada rede e coloquei tudo na fila para segunda, quarta e sexta, às 18h. Só falta você aprovar os do YouTube no PostMovo.',
		chatDone: 'Agendado no PostMovo',
		chatApp: {
			using: 'Usando o PostMovo',
			newChat: 'Novo chat',
			search: 'Buscar chats',
			library: 'Biblioteca',
			ask: 'Pergunte alguma coisa'
		}
	},
	youtube: {
		title: 'Você aprova cada vídeo e cada resposta no YouTube',
		text: 'O PostMovo usa o YouTube API Services para publicar seus vídeos e mostrar os comentários e os números deles. Nada vai para o YouTube sem a sua aprovação.',
		approve: {
			title: 'Você confere cada vídeo',
			text: 'Você entra no PostMovo, confere o vídeo, o título e as configurações e agenda ou publica por conta própria. Cada resposta a um comentário também é enviada por você.'
		},
		assistants: {
			title: 'Assistentes de IA e aplicativos perguntam antes',
			text: 'O que o ChatGPT, o Claude, a API, a CLI ou o n8n agendam para o YouTube espera até você aprovar no PostMovo. Se o vídeo, o texto ou as configurações mudarem, você precisa aprovar de novo.'
		},
		data: {
			title: 'Você decide quem vê seus dados',
			text: 'Um assistente ou aplicativo só vê seu canal do YouTube, seus comentários e seus números se você permitir a conexão, e só nos espaços de trabalho que você escolher. Você pode remover o acesso quando quiser.'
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
		trial: 'dias grátis para testar',
		price: 'ao mês para {essentialsChannels} canais, ou {yearly} ao ano'
	},
	cta: {
		title: 'Coloque suas redes sociais [em dia]',
		note: 'Grátis nos primeiros {trial} dias. Criar a conta não pede cartão.'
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
					'No YouTube, cada vídeo e cada resposta a um comentário espera até você aprovar no PostMovo.'
				]
			},
			{
				question: 'O PostMovo tem API e webhooks?',
				answer: [
					'Sim. Toda conta inclui a API REST para posts, mídia e canais, webhooks para eventos de posts e canais, um SDK para TypeScript, uma CLI e um node do n8n.',
					'Vídeos e respostas do YouTube enviados pela API esperam até você aprovar no PostMovo.'
				]
			},
			{
				question: 'Que métricas o PostMovo mostra?',
				answer: [
					'Em Analytics, você vê visualizações, engajamento, seguidores e mais de cada post e canal, com dados da API oficial de cada rede. Você pode exportar um relatório em PDF ou compartilhar um resumo como post.'
				]
			},
			{
				question: 'Posso trabalhar em equipe?',
				answer: [
					'Sim. Os planos Team e Agency têm membros de equipe ilimitados, níveis de acesso e aprovação de conteúdo, para que um post possa aguardar revisão antes de ir ao ar.'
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
