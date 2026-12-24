import type en from '../en/channels';

// Channels page (`index`) and channel page (`page`) texts. Filled in by the page:
//   {name}         the channel's name, never translated; every network takes the masculine
//                  article here ("o {name}", "no {name}", "do {name}"), never a feminine one
//   {formats}      what the channel publishes, from `pages.formats.*.title` (capitalised, so it
//                  only follows a colon or opens a sentence)
//   {formatsText}  the same inside a sentence, from `pages.formats.*.text`
//   {names}        channel names joined with "e"
//   {open}         the channels open today, joined with "ou"
//   {count}        how many networks PostMovo publishes to
//   {free}         how many channels are free
//   {pricing}      the price sentence from `pricing.line`
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count} CANAIS',
		title: 'Todos os canais, um só calendário',
		lead: 'Agende posts e vídeos em {count} redes, dê a cada uma sua própria versão e veja o que funcionou. Algumas redes precisam aprovar nosso aplicativo antes que os clientes possam conectá-las; vamos liberando conforme as aprovações chegam.',
		// The mark on each channel's card.
		availableNow: 'Já disponível',
		openingSoon: 'Em breve',
		band: {
			title: 'Um post, todos os canais',
			text: 'Conecte seus canais e agende seu primeiro post em minutos. É grátis para até {free} canais.'
		},
		faq: [
			{
				question: 'Quais canais posso conectar hoje?',
				answer: [
					'{names} já estão disponíveis. Os outros serão liberados conforme cada rede aprovar nosso aplicativo; a página de cada um mostra em que pé está.'
				]
			},
			{
				question: 'Por que uma rede precisa aprovar o PostMovo?',
				answer: [
					'Muitas redes analisam os aplicativos antes que eles possam publicar em nome dos usuários delas. Só liberamos um canal desses quando a análise termina, para que o que você conecta funcione do jeito que descrevemos.'
				]
			},
			{
				question: 'Posso publicar o mesmo conteúdo em vários canais?',
				answer: [
					'Sim. Escreva um post, escolha os canais e dê a cada um seu próprio texto, mídia e configurações antes de agendar.'
				]
			},
			{
				question: 'Quanto custa cada canal?',
				answer: ['{pricing}']
			},
			{
				question: 'Falta alguma rede?',
				answer: ['Solicite pela janela Conectar, dentro do app.']
			}
		]
	},
	page: {
		title: 'Agendador de posts do {name}: {formatsText}',
		lead: 'Agende {formatsText} no {name} em massa, deixe seu agente de IA criar os rascunhos e gerencie todos os comentários em um só painel. O PostMovo une rascunhos feitos por IA a análises de verdade, para que seu canal do {name} continue ativo sem você precisar ficar de olho.',
		leadPublish:
			'Agende {formatsText} no {name} em massa, deixe seu agente de IA criar os rascunhos e veja tudo em um só calendário, junto com seus outros canais. Seu canal do {name} continua ativo sem você precisar ficar de olho.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: 'Já disponível',
		opensWhenApproved: 'Disponível quando o {name} aprovar nosso aplicativo',
		// Names the four cards under the headline for screen readers.
		cardsLabel: 'Funcionalidades para o {name}',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: 'Agende posts no {name} em massa',
				text: 'Coloque na fila um mês inteiro de {formatsText} em minutos. Defina horários de publicação próprios para o {name}, e o PostMovo mantém o canal ativo, sem lembretes nem correria de última hora.'
			},
			planner: {
				title: 'Planejador de conteúdo com IA para o {name}',
				text: 'Peça ao Claude, ao ChatGPT ou ao Codex uma semana de posts para o {name}. Eles escrevem as legendas com a sua voz e colocam tudo no seu calendário como rascunhos, prontos para revisão.'
			},
			inbox: {
				title: 'Responda todos os comentários do {name} em um só lugar',
				text: 'Chega de pular de aba em aba. Leia e responda os comentários do {name} dentro do PostMovo, com respostas salvas e um filtro para os que precisam de você.'
			},
			everyNetwork: {
				title: 'Publique no {name} e em todas as outras redes',
				text: 'Escreva uma vez e dê ao {name} e aos seus outros canais uma versão própria do mesmo post, cada uma com seu texto, sua mídia e suas configurações.'
			},
			analytics: {
				title: 'Análises do {name} que ajudam de verdade',
				text: 'Veja quais posts do {name} geram visualizações e engajamento, compare-os de forma justa e agende mais do que já funciona.'
			},
			teams: {
				title: 'Feito para equipes',
				text: 'Convide colegas e defina quem escreve os posts do {name} e quem aprova.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: 'Planeje, agende posts no {name} e aumente o engajamento, tudo em um só app',
			text: 'Um agendador de posts do {name} deve fazer mais do que publicar na hora. O PostMovo reúne seu agente de IA, um calendário de conteúdo compartilhado, uma caixa de entrada de comentários e números reais, para que todo o seu fluxo de marketing no {name} caiba em uma janela, e não em cinco.',
			textPublish:
				'Um agendador de posts do {name} deve fazer mais do que publicar na hora. O PostMovo reúne seu agente de IA, um calendário de conteúdo compartilhado e aprovações em equipe, para que todo o seu trabalho no {name} caiba em uma janela, e não em cinco.',
			allInOne: {
				title: 'A ferramenta de marketing completa para o {name}',
				text: 'Agende {formatsText} em um calendário semanal ou mensal, crie legendas com IA e aprove com a equipe, tudo em uma só janela, feita para equipes que realmente entregam.'
			},
			ai: {
				title: 'Turbine a criação de conteúdo para o {name} com IA',
				text: 'Chega de caixa de texto em branco. Conecte o Claude, o ChatGPT ou o Codex via MCP, e eles escrevem legendas para o {name} no seu tom e colocam tudo no seu calendário de conteúdo, prontas para agendar ou revisar.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: 'Publique seu conteúdo do {name} em todas as redes',
				text: 'Escreva um post e publique em {names} com um único clique. Cada rede recebe sua própria legenda, mídia e configurações.'
			},
			approvals: {
				title: 'Aprovações em equipe, sem planilha',
				text: 'Convide editores, revisores e clientes. Defina quem escreve os posts do {name} e quem aprova, e pare de correr atrás de aprovação em conversas de chat.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: 'Saiba o que funciona no {name}',
				text: 'Veja visualizações e engajamento por post, ordene para achar os que deram certo e agende mais posts assim.'
			},
			inbox: {
				title: 'Tudo em uma só caixa de entrada',
				text: 'Mantenha o {name} ao lado dos canais em que seu público responde e cuide dos comentários em uma só caixa de entrada.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt:
				'Planeje os posts da semana que vem no {name} sobre nosso cardápio de primavera e agende nos próximos horários livres.',
			reply: 'Escrevi cinco posts para o {name} e coloquei na sua fila, de segunda a sexta.',
			firstPost: 'A primavera chegou, e nosso novo cardápio também 🌸',
			secondPost: 'Bastidores: nossa primeira sessão de fotos ao nascer do sol'
		},
		youtube: {
			ai: 'Conecte o Claude, o ChatGPT ou o Codex via MCP, e eles escrevem títulos e descrições para o YouTube no seu tom e salvam tudo como rascunho. Você aprova cada envio no PostMovo.',
			prompt:
				'Planeje os vídeos da semana que vem no YouTube sobre nosso cardápio de primavera e salve como rascunhos.',
			reply:
				'Salvei cinco rascunhos para o YouTube, de segunda a sexta. Abra cada um no PostMovo para aprovar.',
			bulk: 'Adicione quantos posts quiser à fila do YouTube ou arraste rascunhos para o calendário. Seu agente de IA pode preparar os rascunhos de uma semana inteira, e você aprova cada um.',
			assistant:
				'Seu assistente pode preparar os posts. Conecte-o ao servidor MCP do PostMovo e peça rascunhos para o YouTube; depois, você abre cada rascunho no PostMovo e agenda ou publica. O assistente não vê seus comentários, números nem dados do canal do YouTube.',
			api: 'Sim, para rascunhos. A API REST, o SDK e a CLI criam rascunhos do YouTube com vídeo, título e descrição. Você aprova cada envio no PostMovo, e os webhooks avisam quando o vídeo é publicado.'
		},
		limits: {
			title: 'Limites de caracteres e mídia no {name}',
			text: 'O que cabe em um post do {name}. O PostMovo confere cada post com esses limites antes do agendamento.',
			rows: {
				text: 'Caracteres',
				images: 'Imagens por post',
				video: 'Vídeo',
				comments: 'Comentários no PostMovo',
				insights: 'Números em Análises',
				deletes: 'Excluir um post enviado'
			},
			yes: 'Sim',
			no: 'Não',
			all: 'Todos os limites de mídia'
		},
		networks: {
			facebook: {
				connect: 'Entre com o Facebook e escolha uma Página que você administra.',
				rule: 'Um post leva várias fotos ou um vídeo. Um Story leva uma única foto ou um único vídeo.'
			},
			instagram: {
				connect:
					'É preciso ter uma conta comercial ou de criador. Entre com o Instagram, ou pelo Facebook se a conta estiver vinculada a uma Página.',
				rule: 'Um carrossel pode misturar fotos e vídeos. Um Story é publicado sem legenda.'
			},
			threads: {
				connect: 'Entre com a sua conta do Threads.',
				rule: 'Um emoji conta como mais de um caractere, e um texto maior pode sair como uma sequência de posts.'
			},
			linkedin: {
				connect:
					'Entre com o LinkedIn e publique no seu perfil ou em uma Página que você administra.',
				rule: 'Além de imagens e vídeo, um post pode levar um documento PDF, Word ou PowerPoint. Os posts seguintes de uma sequência aparecem como comentários.'
			},
			bluesky: {
				connect:
					'Informe seu usuário e uma senha de aplicativo, criada no Bluesky em Settings › Privacy and security › App passwords.',
				rule: 'Um post leva imagens ou um vídeo, não os dois. Um GIF animado é publicado como vídeo.'
			},
			x: {
				connect: 'Entre com o X. Para publicar no X, é preciso ter um plano pago do PostMovo.',
				rule: 'Todo link conta igual, não importa o tamanho. Contas X Premium podem escrever textos bem mais longos.'
			},
			tiktok: {
				connect: 'Entre com uma conta pessoal ou comercial do TikTok.',
				rule: 'Um post é um vídeo ou um conjunto de fotos, nunca só texto.'
			},
			youtube: {
				connect: 'Entre com o Google e escolha o canal.',
				rule: 'Cada envio é um vídeo com título. Vídeos curtos, verticais ou quadrados, saem como Shorts.'
			},
			googlebusiness: {
				connect: 'Entre com a conta do Google que administra o perfil e escolha o local.',
				rule: 'Uma atualização também pode ser uma oferta ou um evento. O Google analisa cada uma antes de exibir.'
			},
			pinterest: {
				connect: 'Conecte uma conta comercial do Pinterest.',
				rule: 'Cada Pin vai para uma das suas pastas, e um Pin de vídeo precisa de uma capa.'
			},
			mastodon: {
				connect: 'Informe o endereço do seu servidor e entre por lá.',
				rule: 'Todo link conta igual, não importa o tamanho. Seu servidor pode ter limites próprios.'
			},
			discord: {
				connect:
					'Adicione o bot do PostMovo a um servidor que você administra ou cole o endereço de um webhook.',
				rule: 'Aqui o PostMovo só envia mensagens; as respostas ficam no Discord.'
			},
			telegram: {
				connect:
					'Adicione o bot do PostMovo ao seu canal ou grupo como administrador que pode publicar e envie um comando por lá.',
				rule: 'O texto que acompanha uma imagem ou um vídeo tem um limite menor. O que não couber segue em uma segunda mensagem.'
			},
			slack: {
				connect:
					'Autorize o PostMovo no seu workspace do Slack e escolha os canais em que ele publica.',
				rule: 'Para um canal privado, convide o PostMovo primeiro. Ele envia seus posts e não lê suas conversas.'
			},
			tumblr: {
				connect:
					'Entre com o Tumblr. Os posts vão para o seu blog principal, a menos que você escolha outro.',
				rule: 'Um post leva imagens ou um vídeo.'
			},
			wordpress: {
				connect:
					'Informe o endereço do site, seu usuário e uma senha de aplicativo criada em Users › Profile.',
				rule: 'Um post precisa de título. O Markdown vira títulos, listas e links.'
			},
			devto: {
				connect: 'Cole uma chave de API de Settings › Extensions no DEV.',
				rule: 'Um artigo precisa de título e pode ter tags. A capa é um link para uma imagem.'
			},
			hashnode: {
				connect: 'Cole seu token de acesso. O blog precisa do Hashnode Pro.',
				rule: 'Um artigo precisa de título e vai para o blog que você escolher.'
			},
			nostr: {
				connect: 'Informe sua chave privada. O PostMovo a guarda criptografada.',
				rule: 'Um relay pode ter um limite próprio, mais curto.'
			},
			twitch: {
				connect: 'Entre com a Twitch. O PostMovo escreve no chat do seu próprio canal.',
				rule: 'Uma mensagem é uma linha de texto, sem imagens.'
			},
			kick: {
				connect: 'Entre com a Kick. O PostMovo escreve no chat do seu próprio canal.',
				rule: 'Uma mensagem é uma linha de texto, sem imagens.'
			},
			dribbble: {
				connect: 'Entre com o Dribbble. Sua conta precisa ter permissão para enviar shots.',
				rule: 'Um shot é uma imagem em 4:3 com título e pode ter tags.'
			},
			whop: {
				connect: 'Cole uma chave de API do painel de desenvolvedor da Whop.',
				rule: 'Cada post vai para o fórum que você escolher.'
			},
			listmonk: {
				connect: 'Informe o endereço do seu servidor e um usuário de API de Admin › Users.',
				rule: 'Uma campanha precisa de um assunto e de uma lista.'
			},
			pixelfed: {
				connect: 'Informe o endereço do seu servidor e entre por lá.',
				rule: 'Um post é uma foto ou um álbum. Seu servidor pode ter limites próprios.'
			},
			peertube: {
				connect:
					'Informe o endereço do seu servidor, seu usuário e sua senha. O PostMovo não guarda a senha.',
				rule: 'Um vídeo precisa de título e de um canal. Ele aparece quando o servidor termina de processá-lo.'
			},
			lemmy: {
				connect: 'Informe o endereço do seu servidor, seu usuário e sua senha.',
				rule: 'Todo post precisa de um título e de uma comunidade, cujas regras valem. Leva texto, um link ou uma imagem.'
			},
			piefed: {
				connect: 'Informe o endereço do seu servidor, seu usuário e sua senha.',
				rule: 'Todo post precisa de um título e de uma comunidade, cujas regras valem. Leva texto, um link ou uma imagem.'
			}
		},
		band: {
			title: 'Descomplique o {name}',
			text: 'Prepare com antecedência um mês de posts para o {name} e agende para irem ao ar na hora certa. Sobra mais tempo para o que você ama.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'Como configurar posts automáticos no {name} com o PostMovo?',
				answer:
					'Conecte sua conta do {name} em Canais, defina os horários de publicação e adicione posts à fila do {name}. Cada post ocupa o próximo horário livre, e o PostMovo publica nesse horário.'
			},
			bulk: {
				question: 'Como agendar vários posts no {name} de uma vez?',
				answer:
					'Adicione quantos posts quiser à fila do {name} ou arraste rascunhos para o calendário. Você também pode pedir ao seu agente de IA que planeje e agende uma semana inteira em um só pedido.'
			},
			formats: {
				question: 'O que posso publicar no {name}?',
				answer:
					'{formats}. O editor de posts mostra as configurações disponíveis no {name} e confere os limites de tamanho e de mídia antes de você agendar.'
			},
			available: {
				question: 'O {name} já está disponível?',
				answerOpen: 'Sim. Você já pode conectar o {name}.',
				answerDraft:
					'Sim. Você já pode conectar o {name}. Enquanto o {name} analisa a publicação direta, seus posts chegam como rascunhos à sua caixa de entrada do {name}, e você publica pelo app.',
				answerLater:
					'O {name} será liberado para os clientes assim que o {name} aprovar nosso aplicativo. Comece grátis agora com {open} e conecte o {name} quando ele for liberado.'
			},
			free: {
				question: 'Existe um agendador gratuito para o {name}?',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'O {name} faz parte dos planos pagos, que começam em {price} por canal ao mês, ou {yearly} na cobrança anual. O plano Grátis cobre outros {free} canais.'
			},
			analytics: {
				question: 'Quais análises do {name} o PostMovo mostra?',
				answer:
					'Visualizações, engajamento e variação de seguidores do seu canal do {name} e de cada post, com um relatório que você pode exportar.'
			},
			assistant: {
				question: 'Posso agendar posts no {name} pelo Claude ou por outro assistente de IA?',
				answer:
					'Sim. Conecte seu assistente ao servidor MCP do PostMovo e peça para ele criar rascunhos ou agendar posts no {name}. Tudo aparece no seu calendário, onde você pode revisar antes.'
			},
			api: {
				question: 'O PostMovo tem uma API pública para agendar posts no {name}?',
				answer:
					'Sim. A API REST, o SDK e a CLI criam e agendam posts no {name} do mesmo jeito que o app, e os webhooks avisam quando eles são publicados.'
			}
		}
	}
};

export default channels;
