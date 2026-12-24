import type en from '../en/features';

// Feature page texts (`/features/<slug>`). `{free}` (how many channels are free), `{price}` (a
// price with its currency sign, so never type a number or a sign next to it) and `{name}` (the
// feature's name: Publicar, Criar, Comunidade, Análises, Colaborar) are filled in by the page.
// App pages and tabs: Publicar, Comunidade, Análises, Início, Revisão, Fila, Rascunhos, Enviados.
// Roles: Admin, Editor, Aprovador, Visualizador. The composer is "editor de posts", so it is never
// mistaken for the Editor role.
const features: typeof en = {
	page: {
		cta: 'Comece grátis',
		pricing: 'Ver preços',
		note: 'Grátis para até {free} canais; depois, {price} por canal ao mês',
		sectionsLabel: 'O que você faz em {name}',
		worksTitle: 'Canais compatíveis com {name}',
		worksText:
			'Algumas redes já estão disponíveis. As outras serão liberadas conforme cada rede aprovar o aplicativo do PostMovo.',
		availableNow: 'Já disponível',
		openingNext: 'Próximos a chegar',
		moreTitle: 'Mais no PostMovo',
		moreText:
			'Um só espaço de trabalho para ideias, publicações, comentários, números e sua equipe.',
		hub: {
			title: 'Uma ferramenta de gestão de redes sociais, do começo ao fim',
			lead: 'Reúna ideias, agende posts, responda comentários e veja os números em um só workspace: por conta própria, com a equipe ou por um agente de IA.',
			more: 'Mais sobre {name}'
		}
	},
	publish: {
		headline: 'Um calendário de redes sociais de arrastar e soltar',
		lead: 'Planeje a semana em um só calendário, dê a cada canal sua própria fila e seus horários de publicação, e deixe o PostMovo publicar cada post na hora marcada.',
		sections: [
			{
				title: 'Veja a semana inteira antes de ela ir ao ar',
				body: 'O calendário tem visualizações de dia, semana e mês. Nas visualizações de dia e de semana, arraste um post agendado para um novo horário, e ele se ajusta a intervalos de 15 minutos. O novo horário é salvo quando você solta, e dá para desfazer.',
				points: [
					'Visualizações de dia, semana e mês',
					'Arraste um post para movê-lo',
					'Horários em intervalos de 15 minutos'
				],
				aside: {
					label: 'Mover um post',
					rows: [
						{
							text: 'Abra a visualização de semana'
						},
						{
							text: 'Arraste o post para um novo horário'
						},
						{
							text: 'Solte, e o horário é salvo'
						}
					]
				}
			},
			{
				title: 'Uma fila para cada canal',
				body: 'Defina os horários de publicação e o fuso horário de cada canal. Adicione um post à fila, e ele ocupa o próximo horário livre daquele canal. Pause uma fila, e os posts agendados esperam até você retomar.',
				points: [
					'Horários de publicação para cada canal',
					'Um fuso horário para cada canal',
					'Pause e retome uma fila'
				],
				aside: {
					label: 'Como funciona uma fila',
					rows: [
						{
							text: 'Defina os horários de publicação de um canal'
						},
						{
							text: 'Adicione um post à fila dele'
						},
						{
							text: 'O post ocupa o próximo horário livre'
						}
					]
				}
			},
			{
				title: 'Um post, uma versão para cada canal',
				body: 'Escreva um post uma vez e depois ajuste o texto, a mídia e as configurações de cada canal. O editor de posts confere os limites de tamanho e de mídia de cada rede antes de você agendar.',
				points: [
					'Texto e mídia para cada canal',
					'Limites de tamanho e de mídia conferidos antes de agendar',
					'Agendamento do primeiro comentário'
				],
				aside: {
					label: 'Uma ideia, três versões',
					rows: [
						{
							text: 'YouTube',
							note: 'Um Short com título e descrição'
						},
						{
							text: 'Discord',
							note: 'Um anúncio no canal'
						},
						{
							text: 'Telegram',
							note: 'Um post no canal'
						}
					]
				}
			},
			{
				title: 'Saiba em que pé está cada post',
				body: 'A página Publicar tem uma aba para cada etapa, para você sempre saber o que está agendado, o que ainda está sendo escrito, o que aguarda aprovação e o que já foi publicado. Você também pode excluir um post já enviado do YouTube, Bluesky, Mastodon, WordPress e outras redes que permitem, sem sair do PostMovo.',
				points: [
					'Abas Fila, Rascunhos, Aprovações e Enviados',
					'Visualização em lista e em calendário',
					'Exclua da rede um post já enviado'
				],
				aside: {
					label: 'Abas de Publicar',
					rows: [
						{
							text: 'Fila',
							note: 'Agendados para sair'
						},
						{
							text: 'Rascunhos',
							note: 'Ainda sendo escritos'
						},
						{
							text: 'Aprovações',
							note: 'Aguardando aprovação'
						},
						{
							text: 'Enviados',
							note: 'Publicados'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'O PostMovo cobra por post?',
				answer: [
					'Não. O preço do PostMovo é por canal conectado, nunca por post. O plano Grátis cobre até três canais.'
				]
			},
			{
				question: 'Cada canal pode publicar em horários próprios?',
				answer: [
					'Sim. Cada canal tem sua própria fila, com seus horários de publicação e seu fuso horário. Um post adicionado a uma fila ocupa o próximo horário livre daquele canal.'
				]
			},
			{
				question: 'Posso mudar o horário de um post depois de agendar?',
				answer: [
					'Sim. Arraste o post para um novo horário na visualização de dia ou de semana do calendário. Ele se ajusta a intervalos de 15 minutos, e o novo horário é salvo quando você solta.'
				]
			},
			{
				question: 'Um agente de IA pode agendar posts por mim?',
				answer: [
					'Sim. Conecte o Claude, o ChatGPT, o Cursor ou outro cliente MCP ao servidor MCP do PostMovo. O que ele agendar aparece no seu calendário, onde você pode revisar.',
					'Para o YouTube, ele prepara rascunhos, e você aprova cada envio no PostMovo.'
				]
			}
		]
	},
	create: {
		headline: 'Um quadro de ideias para seus posts nas redes sociais',
		lead: 'Salve as ideias assim que elas surgirem, organize com tags e transforme as melhores em posts quando chegar a hora.',
		sections: [
			{
				title: 'Guarde todas as ideias em um só lugar',
				body: 'Reúna as ideias em um só quadro, em vez de espalhá-las por notas, conversas e capturas de tela. Uma ideia pode ser só uma frase solta. Você decide depois se ela vira post.',
				points: [
					'Um quadro para todas as ideias',
					'Anotações soltas também valem',
					'Uma ideia continua sendo ideia até você transformá-la em post'
				],
				aside: {
					label: 'No quadro',
					rows: [
						{
							text: 'Uma pergunta que um cliente fez',
							note: 'Ideia'
						},
						{
							text: 'Bastidores do novo lançamento',
							note: 'Ideia'
						},
						{
							text: 'Três erros que cometemos este ano',
							note: 'Ideia'
						}
					]
				}
			},
			{
				title: 'Tags que mantêm o quadro fácil de ler',
				body: 'Marque as ideias por tema, campanha ou formato, para que as ideias relacionadas fiquem juntas na hora de planejar a semana.',
				points: [
					'Tags para temas e campanhas',
					'Agrupe ideias por formato',
					'Encontre ideias relacionadas mais rápido'
				],
				aside: {
					label: 'Exemplos de tags',
					rows: [
						{
							text: 'Lançamento',
							note: 'Campanha'
						},
						{
							text: 'Passo a passo',
							note: 'Tema'
						},
						{
							text: 'Vídeo curto',
							note: 'Formato'
						}
					]
				}
			},
			{
				title: 'Modelos para os posts que se repetem',
				body: 'Salve como modelo a estrutura de um post que você escreve com frequência, como uma atualização semanal ou uma nota de lançamento. Da próxima vez, comece por ele e mude só o que for novo.',
				points: [
					'Modelos de post reutilizáveis',
					'Comece por um modelo e depois edite',
					'Menos digitação nos posts recorrentes'
				],
				aside: {
					label: 'Bons modelos',
					rows: [
						{
							text: 'Atualização semanal',
							note: 'Toda sexta-feira'
						},
						{
							text: 'Anúncio de vídeo novo',
							note: 'A cada upload'
						},
						{
							text: 'Nota de versão',
							note: 'A cada lançamento'
						}
					]
				}
			},
			{
				title: 'Da ideia ao post agendado',
				body: 'Quando uma ideia estiver pronta, transforme-a em post. Dê a cada canal sua própria versão e depois escolha um horário ou adicione o post a uma fila.',
				points: [
					'Transforme uma ideia em post',
					'Uma versão para cada canal',
					'Agende ou adicione a uma fila'
				],
				aside: {
					label: 'Da ideia ao post',
					rows: [
						{
							text: 'Escolha uma ideia do quadro'
						},
						{
							text: 'Transforme em post e ajuste cada versão'
						},
						{
							text: 'Agende ou adicione a uma fila'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Para que serve o quadro de ideias?',
				answer: [
					'Ele guarda as ideias de posts até a hora de escrevê-las. Você pode marcar as ideias com tags e transformar qualquer uma delas em post.'
				]
			},
			{
				question: 'Uma ideia é publicada sozinha?',
				answer: ['Não. Uma ideia fica no quadro até você transformá-la em post e agendar.']
			},
			{
				question: 'As tags e os modelos estão incluídos?',
				answer: ['Sim. Fazem parte de todos os planos, inclusive do Grátis.']
			},
			{
				question: 'Posso usar o quadro de ideias de graça?',
				answer: ['Sim. O plano Grátis guarda até 100 ideias. Os planos pagos não têm limite.']
			}
		]
	},
	community: {
		headline: 'Uma caixa de entrada para seus comentários nas redes sociais',
		lead: 'Leia e responda os comentários dos seus canais em um só lugar, com respostas salvas para as perguntas que chegam toda semana.',
		sections: [
			{
				title: 'Os comentários dos seus canais em uma só lista',
				body: 'A Comunidade reúne os comentários em uma só caixa de entrada, para você responder às pessoas sem precisar visitar cada rede.',
				points: [
					'Uma só caixa de entrada para os comentários',
					'Sem ficar trocando de app',
					'Responda sem sair do PostMovo'
				],
				aside: {
					label: 'Responder um comentário',
					rows: [
						{
							text: 'Abra a Comunidade'
						},
						{
							text: 'Escolha um comentário'
						},
						{
							text: 'Escreva sua resposta e envie'
						}
					]
				}
			},
			{
				title: 'Respostas salvas para as perguntas de sempre',
				body: 'Salve uma resposta que você escreve com frequência e insira com um clique. É ideal para as perguntas que voltam toda semana.',
				points: [
					'Salve a resposta uma vez',
					'Insira com um clique',
					'Útil para preços, links e horários de funcionamento'
				],
				aside: {
					label: 'Respostas que vale salvar',
					rows: [
						{
							text: 'Onde posso comprar?',
							note: 'Link da loja'
						},
						{
							text: 'Quando sai o próximo vídeo?',
							note: 'Seus dias de publicação'
						},
						{
							text: 'Vocês entregam no exterior?',
							note: 'Condições de envio'
						}
					]
				}
			},
			{
				title: 'Dê conta quando os comentários se acumulam',
				body: 'Ordene os posts pelos mais recentes ou pelos que têm mais comentários sem resposta, e filtre por canal ou por status. Quando terminar de cuidar de um post, marque todos os comentários dele como respondidos.',
				points: [
					'Ordene por recentes ou por comentários sem resposta',
					'Filtre por canal e por status',
					'Marque todos como respondidos'
				],
				aside: {
					label: 'Esvazie uma caixa de entrada cheia',
					rows: [
						{
							text: 'Ordene por mais comentários sem resposta'
						},
						{
							text: 'Use uma resposta salva onde ela couber'
						},
						{
							text: 'Marque o restante como respondido'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Com quais redes a Comunidade funciona?',
				answer: [
					'Com os canais marcados como disponíveis nesta página. Outros entram conforme cada rede aprova o aplicativo do PostMovo.'
				]
			},
			{
				question: 'O que são respostas salvas?',
				answer: [
					'Respostas que você escreve uma vez e guarda. Insira uma delas em uma resposta com um clique.'
				]
			},
			{
				question: 'Posso ocultar um comentário?',
				answer: [
					'Sim. Pela caixa de entrada, você pode responder um comentário, ocultá-lo ou marcá-lo como respondido.'
				]
			},
			{
				question: 'A Comunidade está incluída no preço?',
				answer: ['Sim. Faz parte de todos os planos, inclusive do Grátis.']
			}
		]
	},
	insights: {
		headline: 'Análises de redes sociais para ler em dez minutos',
		lead: 'Acompanhe o desempenho dos seus canais e posts, descubra o que deu certo e exporte um relatório quando precisar.',
		sections: [
			{
				title: 'Os números que importam em cada canal',
				body: 'Em Análises, você vê visualizações, engajamento, seguidores, tempo de exibição e compartilhamentos dos seus canais, e sabe se a semana subiu, caiu ou ficou estável.',
				points: [
					'Visualizações e engajamento',
					'Variação de seguidores',
					'Tempo de exibição e compartilhamentos'
				],
				aside: {
					label: 'O que você vê em Análises',
					rows: [
						{
							text: 'Visualizações',
							note: 'Quantas vezes os posts foram vistos'
						},
						{
							text: 'Engajamento',
							note: 'Como as pessoas reagiram'
						},
						{
							text: 'Seguidores',
							note: 'Quem escolheu ver mais'
						},
						{
							text: 'Tempo de exibição',
							note: 'Quanto tempo as pessoas ficaram'
						}
					]
				}
			},
			{
				title: 'Encontre os posts que deram certo',
				body: 'Uma tabela lista cada post com seus números. Ordene por visualizações, curtidas, comentários ou taxa de engajamento para ver seus melhores posts e fazer mais posts como eles.',
				points: [
					'Uma tabela com seus posts',
					'Ordene para achar os melhores',
					'Veja o resultado de cada post'
				],
				aside: {
					label: 'Uma checagem semanal',
					rows: [
						{
							text: 'Compare esta semana com a anterior'
						},
						{
							text: 'Ordene a tabela de posts'
						},
						{
							text: 'Anote o que testar em seguida'
						}
					]
				}
			},
			{
				title: 'Relatórios prontos para entregar',
				body: 'Exporte um relatório em PDF ou Markdown. Você também pode transformar um resumo em post para compartilhar seu progresso.',
				points: ['Relatórios em PDF', 'Relatórios em Markdown', 'Transforme um resumo em post'],
				aside: {
					label: 'Exportar como',
					rows: [
						{
							text: 'PDF',
							note: 'Para enviar ou imprimir'
						},
						{
							text: 'Markdown',
							note: 'Para colar nas suas notas'
						},
						{
							text: 'Post',
							note: 'Para compartilhar seu progresso'
						}
					]
				}
			},
			{
				title: 'Uma meta de publicações sempre à vista',
				body: 'Defina uma meta semanal de publicações para cada canal e acompanhe sua sequência em Início. Você vê na hora se a semana está no ritmo.',
				points: [
					'Uma meta semanal para cada canal',
					'Sua sequência atual',
					'Um placar na página Início'
				],
				aside: {
					label: 'No placar de Início',
					rows: [
						{
							text: 'Meta de publicações',
							note: 'Quanto você se propôs a publicar por semana'
						},
						{
							text: 'Sequência',
							note: 'Semanas seguidas com um post enviado'
						},
						{
							text: 'Pontuação de comentários',
							note: 'O quanto você mantém os comentários em dia'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Quais redes aparecem em Análises?',
				answer: [
					'Os canais marcados como disponíveis nesta página. Outros entram conforme cada rede aprova o aplicativo do PostMovo.'
				]
			},
			{
				question: 'Posso exportar minhas análises?',
				answer: ['Sim. Exporte um relatório em PDF ou Markdown.']
			},
			{
				question: 'Um agente de IA pode ler minhas análises?',
				answer: [
					'Sim. Um agente de IA conectado ao servidor MCP do PostMovo pode ler os números de cada post, e você pode perguntar a ele quais posts se saíram melhor.',
					'Os números do YouTube são a exceção: você os vê no PostMovo, mas os agentes conectados não.'
				]
			},
			{
				question: 'As Análises estão incluídas no preço?',
				answer: ['Sim. Fazem parte de todos os planos, inclusive do Grátis.']
			}
		]
	},
	collaborate: {
		headline: 'Colaboração em redes sociais com aprovações integradas',
		lead: 'Reúna sua equipe em um só espaço de trabalho, defina quem escreve, quem aprova e quem só acompanha, e não deixe nada ir ao ar sem revisão.',
		sections: [
			{
				title: 'Traga a equipe inteira por um só preço',
				body: 'O preço do PostMovo é por canal conectado, não por pessoa. No plano Team, você convida quantas pessoas precisar, e a fatura só muda quando você adiciona canais ao plano.',
				points: [
					'Membros de equipe ilimitados no plano Team',
					'Sem cobrança por pessoa',
					'Um preço por canal conectado'
				],
				aside: {
					label: 'No plano Team',
					rows: [
						{
							text: 'Canais conectados',
							note: 'Cobrança por canal'
						},
						{
							text: 'Membros de equipe',
							note: 'Sem custo'
						},
						{
							text: 'Espaços de trabalho',
							note: 'Vários'
						}
					]
				}
			},
			{
				title: 'Uma função para cada pessoa',
				body: 'Dê a cada pessoa o acesso de que ela precisa. Admins gerenciam o espaço de trabalho, editores escrevem e agendam, aprovadores revisam os posts, e visualizadores podem ver sem alterar nada.',
				points: [
					'Admin, Editor, Aprovador e Visualizador',
					'Aprovador é ideal para clientes',
					'Visualizadores não alteram posts'
				],
				aside: {
					label: 'Funções',
					rows: [
						{
							text: 'Admin',
							note: 'Gerencia o espaço de trabalho'
						},
						{
							text: 'Editor',
							note: 'Escreve e agenda'
						},
						{
							text: 'Aprovador',
							note: 'Revisa e aprova'
						},
						{
							text: 'Visualizador',
							note: 'Vê, sem alterar nada'
						}
					]
				}
			},
			{
				title: 'Revisão antes de qualquer post ir ao ar',
				body: 'Um editor envia um post a um aprovador, e o post aguarda em Aprovações, na página Publicar, até ser aprovado. Um espaço de trabalho também pode exigir revisão para todos os posts, o que é ideal para trabalhos com clientes.',
				points: [
					'Envie um post para revisão',
					'Uma aba Aprovações para o que está aguardando',
					'Exija revisão para todos os posts'
				],
				aside: {
					label: 'Uma aprovação',
					rows: [
						{
							text: 'Um editor escreve um post e envia para revisão'
						},
						{
							text: 'O aprovador abre Aprovações e aprova'
						},
						{
							text: 'O post vai ao ar no horário agendado'
						}
					]
				}
			},
			{
				title: 'Agentes rascunham, pessoas decidem',
				body: 'Um agente de IA conectado via MCP pode preparar posts para a equipe. Dê a ele acesso a um espaço de trabalho ou a todos, e revise o que ele escrever antes de qualquer publicação.',
				points: [
					'Agentes de IA via MCP',
					'Um espaço de trabalho ou todos',
					'Revisão antes de publicar'
				],
				aside: {
					label: 'Com um agente de IA',
					rows: [
						{
							text: 'Conecte o agente ao PostMovo'
						},
						{
							text: 'Peça rascunhos a ele'
						},
						{
							text: 'Revise e depois agende'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Quanto custa cada membro da equipe?',
				answer: [
					'Nada. Os planos são cobrados por canal conectado, e o plano Team tem membros de equipe ilimitados.'
				]
			},
			{
				question: 'Alguém pode aprovar posts sem poder escrevê-los?',
				answer: [
					'Sim. Um aprovador revisa e aprova posts, mas não pode escrevê-los nem publicá-los, o que é ideal para um cliente ou um gestor.'
				]
			},
			{
				question: 'Onde aparecem os posts que aguardam aprovação?',
				answer: [
					'Em Aprovações, na página Publicar, que lista todos os posts que aguardam uma decisão.'
				]
			},
			{
				question: 'Qual plano inclui aprovações?',
				answer: [
					'O plano Team. Ele adiciona membros de equipe ilimitados, níveis de acesso, aprovação de conteúdo e vários espaços de trabalho.'
				]
			}
		]
	}
};

export default features;
