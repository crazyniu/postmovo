import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'Servidor MCP do PostMovo',
		title: 'Servidor MCP de redes sociais para agentes de IA',
		bullets: [
			'Funciona com Claude, ChatGPT, Cursor, Codex e qualquer cliente MCP',
			'Agende e publique em {count} redes só pedindo',
			'Um prompt e um login no navegador. Sem chave de API'
		],
		cta: 'Começar',
		docs: 'Ler a documentação',
		note: 'Com o PostMovo MCP, agentes de IA usam sua conta do PostMovo pelo Model Context Protocol. Garanta que sempre haja uma pessoa acompanhando. Veja todos os [guias por agente de IA].'
	},
	what: {
		title: 'O que é um servidor MCP de redes sociais?',
		text: 'Um servidor MCP de redes sociais permite que um assistente de IA poste por você. O do PostMovo oferece seus canais, posts, mídias, comentários e números como ferramentas, e assim o Claude, o ChatGPT ou o Cursor criam rascunhos, agendam e publicam quando você pede.',
		ask: {
			title: 'Peça com suas palavras',
			text: 'Diga à sua IA o que postar e quando. Ela escreve, agenda e publica por você.'
		},
		networks: {
			title: '{count} redes de uma vez',
			text: 'Poste no YouTube, TikTok, Instagram, LinkedIn, X e em outras redes a partir de uma só conversa.'
		},
		connect: {
			title: 'Conecte uma vez com um prompt',
			text: 'Nada para instalar. Dê um prompt ao ChatGPT, Claude, Cursor ou Codex e faça login.'
		},
		schedule: {
			title: 'Agende com antecedência',
			text: 'Peça à sua IA para planejar uma semana de conteúdo e escolher os horários. O PostMovo publica na hora marcada.'
		},
		results: {
			title: 'Resultados e comentários',
			text: 'Sua IA pode ler os números dos posts e os comentários da sua caixa de entrada, e responder a eles.'
		},
		account: {
			title: 'Tudo fica na sua conta',
			text: 'A conexão entra com a sua própria conta do PostMovo, para um espaço de trabalho ou para todos.'
		}
	},
	tools: {
		title: 'O que o PostMovo MCP faz?',
		text: 'Estas são as ferramentas que sua IA recebe. O acesso somente leitura serve para consultar; o acesso total inclui as ferramentas que alteram posts ou chegam a uma rede.',
		tool: 'Ferramenta',
		does: 'O que faz',
		readOnly: 'Somente leitura',
		full: 'Acesso total',
		yes: 'Sim',
		no: 'Não',
		reference: 'Todas as descrições estão na [referência de ferramentas].',
		list: {
			list_workspaces: 'Listar os espaços de trabalho que você pode usar',
			list_accounts: 'Listar seus canais conectados',
			list_posts: 'Encontrar posts por status ou data',
			get_post: 'Ler um post e suas variantes',
			validate_post: 'Conferir um post com as regras de cada rede',
			suggest_next_slot: 'Encontrar o próximo horário livre',
			get_post_metrics: 'Ler os números de um post',
			list_inbox: 'Ler os comentários da sua caixa de entrada',
			create_post: 'Salvar um novo rascunho',
			set_post_variants: 'Escrever uma versão para cada canal',
			upload_media_from_url: 'Anexar mídia a partir de um link',
			add_post_to_queue: 'Adicionar um post à fila de um canal',
			schedule_post: 'Agendar um post para um horário definido',
			publish_post_now: 'Publicar um post na hora',
			retry_failed_variants: 'Tentar de novo as variantes que uma rede recusou',
			reply_to_comment: 'Responder a um comentário',
			pause_channel_queue: 'Pausar a fila de um canal'
		}
	},
	connect: {
		title: 'Como conecto um agente de IA ao servidor MCP do PostMovo?',
		text: 'Cole um prompt, faça login e peça. Leva alguns minutos.',
		promptTitle: 'Dê este prompt ao seu agente',
		promptText: 'O mesmo prompt para todos os agentes. Ele não contém nenhum segredo.',
		promptLabel: 'Prompt de configuração',
		linkText: 'Seu cliente só pede um endereço? Cole este link.',
		linkLabel: 'Link MCP do PostMovo',
		signInTitle: 'Faça login e permita o acesso',
		signInText:
			'Seu cliente abre o login do PostMovo no navegador. Escolha o espaço de trabalho, clique em “Permitir acesso” e peça “liste meus canais conectados” para conferir a conexão.',
		points: [
			'Nenhuma chave de API para copiar',
			'Um espaço de trabalho ou todos',
			'Revogue pelo PostMovo quando quiser'
		],
		steps: [
			'Copie o prompt de configuração.',
			'Cole no seu agente. Ele adiciona o servidor ou mostra onde clicar.',
			'Faça login no PostMovo quando o cliente pedir e permita o acesso.',
			'Peça ao seu agente para postar. Comece com rascunhos.'
		],
		setUp: 'Configurar {name}',
		taglines: {
			claude: 'Planeje e agende posts pedindo ao Claude na web, no computador ou no celular.',
			chatgpt: 'Crie rascunhos, agende e publique em uma conversa do ChatGPT.',
			cursor: 'Anuncie o que você acabou de lançar no mesmo editor em que criou.'
		}
	},
	clients: {
		title: 'Instalação por cliente',
		text: 'A maioria dos clientes usa o mesmo link. Cada guia traz os passos exatos e o que fazer se não conectar.',
		client: 'Cliente',
		where: 'Onde adicionar',
		setup: 'Configuração',
		guide: 'Guia do {name}',
		guidesTitle: 'Guias de configuração por agente',
		surfaces: {
			chatgpt: 'Conector personalizado no ChatGPT',
			claude: 'Conector personalizado para web, computador e celular',
			codex: 'MCP remoto no config.toml',
			'claude-code': 'Um comando no terminal',
			cursor: 'mcp.json no Cursor',
			'gemini-cli': 'settings.json no Gemini CLI',
			'github-copilot': 'Servidor MCP no VS Code',
			'vs-code': 'MCP: Add Server',
			grok: 'Conector personalizado ou Grok Build CLI',
			'grok-bot': 'Skill para a API HTTP',
			openclaw: 'openclaw mcp',
			hermes: 'Servidor MCP com OAuth',
			opencode: 'opencode.json',
			perplexity: 'Conector remoto',
			devin: 'MCP Marketplace',
			antigravity: 'Ponte local'
		}
	},
	cli: {
		title: 'Seu agente não é compatível com MCP?',
		text: 'Qualquer agente que execute comandos de shell pode usar a CLI do PostMovo. Todo comando pode devolver JSON, então o agente lê os resultados em vez de adivinhar. Bots e seus próprios aplicativos podem usar a API.',
		cliDocs: 'Documentação da CLI',
		apiDocs: 'Documentação da API',
		agents: 'Todos os agentes de IA'
	},
	orbit: {
		title: 'Um link MCP para todos os seus canais',
		text: 'Conecte suas contas uma vez no PostMovo. Depois, qualquer cliente MCP pode postar nelas, e o PostMovo publica no horário que você definir.'
	},
	security: {
		title: 'O servidor MCP do PostMovo é seguro?',
		text: 'Sua IA trabalha dentro da sua conta do PostMovo, com o acesso que você aprova.',
		oauth: {
			title: 'Login com OAuth, sem chave de API',
			text: 'Seu cliente abre o login do PostMovo no navegador. Nenhuma chave ou senha é colada em uma conversa.'
		},
		access: {
			title: 'Somente leitura ou acesso total',
			text: 'Seu cliente pede mcp:read para consultar a agenda e os resultados, ou mcp:full para criar, agendar e publicar. A página de login mostra qual deles.'
		},
		channels: {
			title: 'Só os seus canais conectados',
			text: 'Sua IA alcança apenas os canais conectados no seu espaço de trabalho do PostMovo, dentro das regras de cada rede.'
		},
		revoke: {
			title: 'Revogue quando quiser',
			text: 'Remova o acesso de um cliente pelo PostMovo a qualquer momento. Os rascunhos continuam no calendário para você revisar.'
		}
	},
	chats: {
		title: 'O que você pode pedir à sua IA?',
		text: 'Tudo o que você pediria a quem cuida das redes sociais na sua equipe. Veja alguns exemplos de conversa.',
		claude: {
			prompt:
				'Liste meus canais conectados e crie, para cada um, um rascunho que anuncie nosso novo recurso.',
			reply:
				'Você tem YouTube, TikTok e Instagram conectados. Salvei três rascunhos, um por canal, para você revisar.',
			done: 'Salvo como rascunhos no PostMovo'
		},
		chatgpt: {
			prompt: 'Agende os três vídeos desta semana no YouTube, um por dia às 10h.',
			reply:
				'Pronto. Segunda, terça e quarta às 10h estão reservadas no YouTube. Aprove os vídeos no PostMovo, por favor.',
			done: 'Agendado no PostMovo'
		},
		cursor: {
			prompt:
				'Qual post da semana passada teve mais visualizações? Responda aos novos comentários dele.',
			reply:
				'Seu vídeo de lançamento teve mais visualizações. Respondi aos dois novos comentários que perguntavam sobre o preço.',
			done: 'Respondido no PostMovo'
		}
	},
	platforms: {
		title: 'Em quais plataformas minha IA pode postar?',
		text: 'Em todas as redes compatíveis com o PostMovo, {count} no total.',
		availableNow: '(já disponível)',
		open: '{live} delas já estão abertas; as outras abrem quando cada rede aprovar nosso aplicativo.',
		youtube:
			'No YouTube, cada vídeo e cada resposta a um comentário espera até você aprovar no PostMovo.',
		approval: 'Como funciona a aprovação'
	},
	copy: {
		copy: 'Copiar',
		copied: 'Copiado',
		aria: 'Copiar: {label}'
	},
	faq: {
		title: 'Perguntas frequentes',
		items: [
			{
				question: 'O que é um servidor MCP?',
				answer: [
					'O Model Context Protocol é a forma padrão de conectar assistentes de IA a aplicativos. Um servidor MCP oferece as ações de um aplicativo como ferramentas que o assistente pode usar. O do PostMovo oferece seus canais, posts, mídias, comentários e números.'
				]
			},
			{
				question: 'O link MCP é secreto?',
				answer: [
					'Não. {mcpUrl} é igual para todo mundo. O acesso vem do login na sua conta do PostMovo, não do link.'
				]
			},
			{
				question: 'Que acesso meu assistente recebe?',
				answer: [
					'A página de login mostra antes de você permitir: somente leitura (mcp:read) para consultar a agenda e os resultados, ou acesso total (mcp:full) para criar, agendar e publicar. Um cliente que não pede nenhum dos dois recebe acesso total, então defina mcp:read na configuração dele se ele só deve consultar. Você pode limitar a conexão a um espaço de trabalho e revogá-la pelo PostMovo a qualquer momento.'
				]
			},
			{
				question: 'Meu assistente pode postar no YouTube?',
				answer: [
					'Sim. Ele escreve o título e a descrição, adiciona o vídeo e agenda como em qualquer outra rede. Depois o PostMovo pede que você aprove o vídeo, porque as regras do YouTube exigem sua aprovação em cada envio, e publica na hora marcada.',
					'O mesmo vale para a resposta a um comentário: ela espera até você enviar no PostMovo.'
				]
			},
			{
				question: 'Meu cliente pede um ID de cliente OAuth. O que eu coloco?',
				answer: [
					'Qualquer nome serve: por exemplo, coloque ChatGPT no ChatGPT e deixe o segredo vazio. Claude, Cursor, VS Code e Gemini CLI se registram sozinhos.'
				]
			},
			{
				question: 'Quanto custa?',
				answer: ['O servidor MCP não tem cobrança à parte e funciona em todos os planos. {pricing}']
			}
		]
	},
	cta: {
		title: 'Deixe sua IA cuidar das suas redes sociais',
		text: 'Adicione o link MCP do PostMovo ao seu assistente e poste em qualquer lugar só pedindo.',
		primary: 'Começar',
		secondary: 'Ver preços'
	}
};

export default mcp;
