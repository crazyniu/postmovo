import type en from '../en/features';

// Feature pages at `/features/<slug>`. `page` holds the words every feature page shares; each
// other entry is one feature's page. `{free}` (how many channels are free), `{price}` (a price
// with its currency sign, so never type a number or a sign next to it) and `{name}` (the feature's
// name: Publicar, Crear, Comunidad, Estadísticas, Colaborar) are filled in by the page.
// App pages and tabs: Publicar, Comunidad, Estadísticas, Inicio, Revisión, Cola, Borradores,
// Enviadas. Roles: Administrador, Editor, Aprobador, Lector. Plans: Gratis, Team.
const features: typeof en = {
	page: {
		cta: 'Empieza gratis',
		pricing: 'Ver precios',
		note: 'Gratis hasta {free} canales; después, {price} por canal al mes',
		sectionsLabel: 'Qué hace {name}',
		worksTitle: '{name} funciona con estos canales',
		worksText:
			'Algunas redes ya están abiertas. Las demás se abrirán a medida que cada red apruebe la aplicación de PostMovo.',
		availableNow: 'Ya disponibles',
		openingNext: 'Próximamente',
		moreTitle: 'Más en PostMovo',
		moreText:
			'Un solo espacio de trabajo para tus ideas, tus publicaciones, los comentarios, las cifras y tu equipo.',
		hub: {
			title: 'Una herramienta de gestión de redes sociales, de principio a fin',
			lead: 'Reúne ideas, programa publicaciones, responde comentarios y consulta los datos en un solo espacio de trabajo: por tu cuenta, con tu equipo o con un agente de IA.',
			more: 'Más sobre {name}'
		}
	},
	publish: {
		headline: 'Un calendario de redes sociales con arrastrar y soltar',
		lead: 'Planifica la semana en un solo calendario, dale a cada canal su propia cola y sus horarios de publicación, y deja que PostMovo lo publique todo a su hora.',
		sections: [
			{
				title: 'Mira toda la semana antes de que salga',
				body: 'El calendario tiene vistas de día, semana y mes. En las vistas de día y de semana, arrastra una publicación programada a otra hora y se ajustará a intervalos de 15 minutos. La nueva hora se guarda al soltar, y puedes deshacer el cambio.',
				points: [
					'Vistas de día, semana y mes',
					'Arrastra una publicación para moverla',
					'Las horas se ajustan a intervalos de 15 minutos'
				],
				aside: {
					label: 'Mover una publicación',
					rows: [
						{
							text: 'Abre la vista de semana'
						},
						{
							text: 'Arrastra la publicación a otra hora'
						},
						{
							text: 'Suelta y la hora queda guardada'
						}
					]
				}
			},
			{
				title: 'Una cola para cada canal',
				body: 'Define los horarios de publicación y la zona horaria de cada canal. Añade una publicación a la cola y ocupará el siguiente horario libre de ese canal. Si pausas una cola, sus publicaciones programadas esperan hasta que la reanudes.',
				points: [
					'Horarios de publicación para cada canal',
					'Una zona horaria para cada canal',
					'Pausa y reanuda una cola'
				],
				aside: {
					label: 'Cómo funciona una cola',
					rows: [
						{
							text: 'Define los horarios de publicación de un canal'
						},
						{
							text: 'Añade una publicación a su cola'
						},
						{
							text: 'La publicación ocupa el siguiente horario libre'
						}
					]
				}
			},
			{
				title: 'Una publicación, una versión para cada canal',
				body: 'Escribe una publicación una vez y adapta el texto, los archivos multimedia y los ajustes a cada canal. El editor comprueba los límites de longitud y de archivos multimedia de cada red antes de que programes.',
				points: [
					'Texto y archivos multimedia para cada canal',
					'Comprobación de longitud y archivos antes de programar',
					'Programación del primer comentario'
				],
				aside: {
					label: 'Una idea, tres versiones',
					rows: [
						{
							text: 'YouTube',
							note: 'Un Short con título y descripción'
						},
						{
							text: 'Discord',
							note: 'Un anuncio en un canal'
						},
						{
							text: 'Telegram',
							note: 'Una publicación en un canal'
						}
					]
				}
			},
			{
				title: 'Ten claro en qué punto está cada publicación',
				body: 'La página Publicar tiene una pestaña para cada etapa, así siempre sabes qué está programado, qué se sigue escribiendo, qué espera aprobación y qué ha salido ya. También puedes eliminar una publicación enviada de YouTube, Bluesky, Mastodon, WordPress y otras redes que lo permiten, sin salir de PostMovo.',
				points: [
					'Pestañas Cola, Borradores, Aprobaciones y Enviadas',
					'Vista de lista y vista de calendario',
					'Elimina de su red una publicación enviada'
				],
				aside: {
					label: 'Pestañas de Publicar',
					rows: [
						{
							text: 'Cola',
							note: 'Programadas para salir'
						},
						{
							text: 'Borradores',
							note: 'Aún en redacción'
						},
						{
							text: 'Aprobaciones',
							note: 'A la espera de aprobación'
						},
						{
							text: 'Enviadas',
							note: 'Publicadas'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: '¿Se cobra por cada publicación?',
				answer: [
					'No. El precio de PostMovo es por canal conectado, nunca por publicación. El plan Gratis cubre hasta tres canales.'
				]
			},
			{
				question: '¿Puede cada canal publicar con su propio horario?',
				answer: [
					'Sí. Cada canal tiene su propia cola, con sus horarios de publicación y su zona horaria. Una publicación añadida a una cola ocupa el siguiente horario libre de ese canal.'
				]
			},
			{
				question: '¿Puedo mover una publicación después de programarla?',
				answer: [
					'Sí. Arrástrala a otra hora en la vista de día o de semana del calendario. Se ajusta a intervalos de 15 minutos y la nueva hora se guarda al soltar.'
				]
			},
			{
				question: '¿Puede un agente de IA programar publicaciones por mí?',
				answer: [
					'Sí. Conecta Claude, ChatGPT, Cursor u otro cliente MCP al servidor MCP de PostMovo. Lo que programe aparece en tu calendario, donde puedes revisarlo.',
					'Para YouTube prepara borradores, y tú apruebas cada vídeo en PostMovo.'
				]
			}
		]
	},
	create: {
		headline: 'Un tablero de ideas para tus publicaciones en redes sociales',
		lead: 'Guarda las ideas en cuanto se te ocurran, etiquétalas y convierte las mejores en publicaciones cuando llegue el momento.',
		sections: [
			{
				title: 'Todas tus ideas en un solo lugar',
				body: 'Reúne las ideas en un tablero en lugar de tenerlas repartidas entre notas, chats y capturas de pantalla. Una idea puede ser una sola línea sin pulir. Ya decidirás después si se convierte en publicación.',
				points: [
					'Un tablero para todas las ideas',
					'Valen las notas sin pulir',
					'Una idea sigue siendo una idea hasta que la conviertes en publicación'
				],
				aside: {
					label: 'En el tablero',
					rows: [
						{
							text: 'Una pregunta que hizo un cliente',
							note: 'Idea'
						},
						{
							text: 'El detrás de cámaras del nuevo lanzamiento',
							note: 'Idea'
						},
						{
							text: 'Tres errores que cometimos este año',
							note: 'Idea'
						}
					]
				}
			},
			{
				title: 'Etiquetas para que el tablero se lea bien',
				body: 'Etiqueta las ideas por tema, campaña o formato, para que las ideas relacionadas queden juntas cuando planifiques la semana.',
				points: [
					'Etiquetas para temas y campañas',
					'Agrupa las ideas por formato',
					'Encuentra antes las ideas relacionadas'
				],
				aside: {
					label: 'Etiquetas de ejemplo',
					rows: [
						{
							text: 'Lanzamiento',
							note: 'Campaña'
						},
						{
							text: 'Tutorial',
							note: 'Tema'
						},
						{
							text: 'Video corto',
							note: 'Formato'
						}
					]
				}
			},
			{
				title: 'Plantillas para las publicaciones que repites',
				body: 'Guarda como plantilla la estructura de una publicación que escribes a menudo, como un resumen semanal o una nota de lanzamiento. La próxima vez, parte de ella y cambia solo lo nuevo.',
				points: [
					'Plantillas de publicaciones reutilizables',
					'Parte de una plantilla y edítala',
					'Menos que escribir en las publicaciones recurrentes'
				],
				aside: {
					label: 'Buenas plantillas',
					rows: [
						{
							text: 'Resumen semanal',
							note: 'Cada viernes'
						},
						{
							text: 'Anuncio de nuevo video',
							note: 'Cada video nuevo'
						},
						{
							text: 'Nota de lanzamiento',
							note: 'Cada lanzamiento'
						}
					]
				}
			},
			{
				title: 'De la idea a la publicación programada',
				body: 'Cuando una idea esté lista, conviértela en publicación. Dale a cada canal su propia versión y luego elige una hora o añádela a una cola.',
				points: [
					'Convierte una idea en publicación',
					'Una versión para cada canal',
					'Prográmala o añádela a una cola'
				],
				aside: {
					label: 'De la idea a la publicación',
					rows: [
						{
							text: 'Elige una idea del tablero'
						},
						{
							text: 'Conviértela en publicación y ajusta cada versión'
						},
						{
							text: 'Prográmala o añádela a una cola'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: '¿Para qué sirve el tablero de ideas?',
				answer: [
					'Guarda las ideas de publicaciones hasta que llegue el momento de escribirlas. Puedes etiquetar las ideas y convertir cualquiera en una publicación.'
				]
			},
			{
				question: '¿Una idea se publica sola?',
				answer: [
					'No. Una idea se queda en el tablero hasta que la conviertes en publicación y la programas.'
				]
			},
			{
				question: '¿Están incluidas las etiquetas y las plantillas?',
				answer: ['Sí. Forman parte de todos los planes, incluido el Gratis.']
			},
			{
				question: '¿Puedo usar el tablero de ideas gratis?',
				answer: ['Sí. El plan Gratis guarda hasta 100 ideas. Los planes de pago no tienen límite.']
			}
		]
	},
	community: {
		headline: 'Una bandeja de entrada de redes sociales para tus comentarios',
		lead: 'Lee y responde los comentarios de tus canales desde un solo lugar, con respuestas guardadas para las preguntas que te hacen cada semana.',
		sections: [
			{
				title: 'Los comentarios de tus canales en una sola lista',
				body: 'Comunidad reúne los comentarios en una sola bandeja de entrada, para que respondas a la gente sin tener que entrar en cada red.',
				points: [
					'Una sola bandeja para los comentarios',
					'Sin saltar de una aplicación a otra',
					'Responde sin salir de PostMovo'
				],
				aside: {
					label: 'Responder un comentario',
					rows: [
						{
							text: 'Abre Comunidad'
						},
						{
							text: 'Elige un comentario'
						},
						{
							text: 'Escribe tu respuesta y envíala'
						}
					]
				}
			},
			{
				title: 'Respuestas guardadas para las preguntas que más se repiten',
				body: 'Guarda una respuesta que escribes a menudo e insértala con un clic. Es ideal para las preguntas que vuelven cada semana.',
				points: [
					'Guarda una respuesta una sola vez',
					'Insértala con un clic',
					'Útil para precios, enlaces y horarios de atención'
				],
				aside: {
					label: 'Respuestas que conviene guardar',
					rows: [
						{
							text: '¿Dónde puedo comprarlo?',
							note: 'Enlace a la tienda'
						},
						{
							text: '¿Cuándo sale el próximo video?',
							note: 'Tus días de publicación'
						},
						{
							text: '¿Hay envíos al extranjero?',
							note: 'Condiciones de envío'
						}
					]
				}
			},
			{
				title: 'Ponte al día cuando se acumulan los comentarios',
				body: 'Ordena las publicaciones por las más recientes o por las que tienen más comentarios sin responder, y filtra por canal o por estado. Cuando hayas terminado con una publicación, marca todos sus comentarios como respondidos.',
				points: [
					'Ordena por recientes o por más sin responder',
					'Filtra por canal y por estado',
					'Marca todo como respondido'
				],
				aside: {
					label: 'Vaciar una bandeja llena',
					rows: [
						{
							text: 'Ordena por más comentarios sin responder'
						},
						{
							text: 'Usa una respuesta guardada donde encaje'
						},
						{
							text: 'Marca el resto como respondido'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: '¿Con qué redes funciona Comunidad?',
				answer: [
					'Con los canales marcados como disponibles en esta página. Se irán sumando más a medida que cada red apruebe la aplicación de PostMovo.'
				]
			},
			{
				question: '¿Qué son las respuestas guardadas?',
				answer: [
					'Respuestas que escribes una vez y conservas. Inserta una en tu respuesta con un clic.'
				]
			},
			{
				question: '¿Puedo ocultar un comentario?',
				answer: [
					'Sí. Desde la bandeja de entrada puedes responder un comentario, ocultarlo o marcarlo como respondido.'
				]
			},
			{
				question: '¿Comunidad está incluida en el precio?',
				answer: ['Sí. Forma parte de todos los planes, incluido el Gratis.']
			}
		]
	},
	insights: {
		headline: 'Estadísticas de redes sociales que se leen en diez minutos',
		lead: 'Mira cómo van tus canales y publicaciones, encuentra lo que funcionó y exporta un informe cuando lo necesites.',
		sections: [
			{
				title: 'Las cifras que importan de cada canal',
				body: 'Estadísticas muestra las visualizaciones, la interacción, los seguidores, el tiempo de visualización y los compartidos de tus canales, para que sepas si una semana fue mejor, peor o igual.',
				points: [
					'Visualizaciones e interacción',
					'Variación de seguidores',
					'Tiempo de visualización y compartidos'
				],
				aside: {
					label: 'Qué muestra Estadísticas',
					rows: [
						{
							text: 'Visualizaciones',
							note: 'Cuántas veces se vieron las publicaciones'
						},
						{
							text: 'Interacción',
							note: 'Cómo reaccionó la gente'
						},
						{
							text: 'Seguidores',
							note: 'Quiénes decidieron ver más'
						},
						{
							text: 'Tiempo de visualización',
							note: 'Cuánto tiempo se quedó la gente'
						}
					]
				}
			},
			{
				title: 'Encuentra las publicaciones que funcionaron',
				body: 'Una tabla muestra cada publicación con sus cifras. Ordénala por visualizaciones, me gusta, comentarios o tasa de interacción para ver tus mejores publicaciones y hacer más como esas.',
				points: [
					'Una tabla con tus publicaciones',
					'Ordénala para encontrar las mejores',
					'Mira qué logró cada publicación'
				],
				aside: {
					label: 'Una revisión semanal',
					rows: [
						{
							text: 'Compara esta semana con la anterior'
						},
						{
							text: 'Ordena la tabla de publicaciones'
						},
						{
							text: 'Anota qué probar después'
						}
					]
				}
			},
			{
				title: 'Informes listos para entregar',
				body: 'Exporta un informe en PDF o Markdown. También puedes convertir un resumen en una publicación para compartir tus avances.',
				points: ['Informes en PDF', 'Informes en Markdown', 'Convierte un resumen en publicación'],
				aside: {
					label: 'Exportar como',
					rows: [
						{
							text: 'PDF',
							note: 'Para enviar o imprimir'
						},
						{
							text: 'Markdown',
							note: 'Para pegar en tus notas'
						},
						{
							text: 'Publicación',
							note: 'Para compartir tus avances'
						}
					]
				}
			},
			{
				title: 'Un objetivo de publicación a la vista',
				body: 'Fija un objetivo semanal de publicación para cada canal y sigue tu racha en Inicio. De un vistazo sabes si esta semana va por buen camino.',
				points: [
					'Un objetivo semanal para cada canal',
					'Tu racha actual',
					'Una tarjeta de resultados en Inicio'
				],
				aside: {
					label: 'En la tarjeta de resultados de Inicio',
					rows: [
						{
							text: 'Objetivo de publicación',
							note: 'Lo que te propusiste publicar cada semana'
						},
						{
							text: 'Racha',
							note: 'Semanas seguidas con una publicación enviada'
						},
						{
							text: 'Puntuación de comentarios',
							note: 'Si llevas los comentarios al día'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: '¿Qué redes cubre Estadísticas?',
				answer: [
					'Los canales marcados como disponibles en esta página. Se irán sumando más a medida que cada red apruebe la aplicación de PostMovo.'
				]
			},
			{
				question: '¿Puedo exportar mis estadísticas?',
				answer: ['Sí. Exporta un informe en PDF o Markdown.']
			},
			{
				question: '¿Puede un agente de IA leer mis estadísticas?',
				answer: [
					'Sí. Un agente de IA conectado al servidor MCP de PostMovo puede leer las cifras de cada publicación, así que puedes preguntarle cuáles funcionaron mejor.',
					'Las cifras de YouTube son la excepción: tú las ves en PostMovo, pero los agentes conectados no.'
				]
			},
			{
				question: '¿Estadísticas está incluida en el precio?',
				answer: ['Sí. Forma parte de todos los planes, incluido el Gratis.']
			}
		]
	},
	collaborate: {
		headline: 'Colaboración en redes sociales con aprobaciones integradas',
		lead: 'Reúne a tu equipo en un mismo espacio de trabajo, decide quién escribe, quién aprueba y quién solo mira, y no dejes que nada salga sin haber pasado una revisión.',
		sections: [
			{
				title: 'Todo el equipo por un solo precio',
				body: 'El precio de PostMovo es por canal conectado, no por persona. En el plan Team puedes invitar a todas las personas que necesites, y la factura solo cambia cuando añades canales a tu plan.',
				points: [
					'Miembros del equipo ilimitados en el plan Team',
					'Sin cuota por persona',
					'Un precio por canal conectado'
				],
				aside: {
					label: 'En el plan Team',
					rows: [
						{
							text: 'Canales conectados',
							note: 'Se factura por canal'
						},
						{
							text: 'Miembros del equipo',
							note: 'Sin cargo'
						},
						{
							text: 'Espacios de trabajo',
							note: 'Varios'
						}
					]
				}
			},
			{
				title: 'Un rol para cada persona',
				body: 'Dale a cada persona el acceso que necesita. Los administradores gestionan el espacio de trabajo, los editores escriben y programan, los aprobadores revisan las publicaciones y los lectores pueden mirar sin cambiar nada.',
				points: [
					'Administrador, Editor, Aprobador y Lector',
					'El rol de Aprobador es ideal para clientes',
					'Los lectores no pueden cambiar publicaciones'
				],
				aside: {
					label: 'Roles',
					rows: [
						{
							text: 'Administrador',
							note: 'Gestiona el espacio de trabajo'
						},
						{
							text: 'Editor',
							note: 'Escribe y programa'
						},
						{
							text: 'Aprobador',
							note: 'Revisa y aprueba'
						},
						{
							text: 'Lector',
							note: 'Mira, no cambia nada'
						}
					]
				}
			},
			{
				title: 'Revisa antes de que salga nada',
				body: 'Un editor envía una publicación a un aprobador, y esta espera en Aprobaciones, dentro de la página Publicar, hasta que se aprueba. Un espacio de trabajo también puede exigir una revisión para cada publicación, ideal para el trabajo con clientes.',
				points: [
					'Envía una publicación a revisión',
					'Una pestaña Aprobaciones con todo lo pendiente',
					'Exige una revisión para cada publicación'
				],
				aside: {
					label: 'Una aprobación',
					rows: [
						{
							text: 'Un editor escribe una publicación y la envía a revisión'
						},
						{
							text: 'El aprobador abre Aprobaciones y la aprueba'
						},
						{
							text: 'La publicación sale a la hora programada'
						}
					]
				}
			},
			{
				title: 'Los agentes redactan, las personas deciden',
				body: 'Un agente de IA conectado mediante MCP puede preparar publicaciones para el equipo. Dale acceso a un espacio de trabajo o a todos, y revisa lo que escribe antes de que se publique nada.',
				points: [
					'Agentes de IA mediante MCP',
					'Un espacio de trabajo o todos',
					'Revisión antes de publicar'
				],
				aside: {
					label: 'Con un agente de IA',
					rows: [
						{
							text: 'Conecta el agente a PostMovo'
						},
						{
							text: 'Pídele borradores'
						},
						{
							text: 'Revísalos y luego programa'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: '¿Cuánto cuesta un miembro del equipo?',
				answer: [
					'Nada. Los planes se cobran por canal conectado, y el plan Team incluye miembros del equipo ilimitados.'
				]
			},
			{
				question: '¿Puede alguien aprobar publicaciones sin poder escribirlas?',
				answer: [
					'Sí. Un aprobador revisa y aprueba publicaciones, pero no puede escribirlas ni publicarlas, lo que encaja con un cliente o un responsable.'
				]
			},
			{
				question: '¿Dónde aparecen las publicaciones pendientes de aprobación?',
				answer: [
					'En Aprobaciones, dentro de la página Publicar, que muestra todas las publicaciones que esperan una decisión.'
				]
			},
			{
				question: '¿Qué plan incluye las aprobaciones?',
				answer: [
					'El plan Team. Añade miembros del equipo ilimitados, niveles de acceso, aprobación de contenido y varios espacios de trabajo.'
				]
			}
		]
	}
};

export default features;
