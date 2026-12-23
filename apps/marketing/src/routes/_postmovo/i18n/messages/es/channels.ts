import type en from '../en/channels';

// Channels page (`index`) and each channel's page (`page`). One set of sentences serves all 13
// channel pages. Words in braces are filled in by the page:
//   {name}         the channel's name, never translated
//   {formats}      what the channel publishes, as written in `pages.formats.*.title`
//   {formatsText}  the same, as written in `pages.formats.*.text`
//   {names}        a list of channel names, already joined ("A, B y C")
//   {open}         the channels open today, already joined with "o"
//   {count}        how many networks PostMovo publishes to
//   {free}         how many channels are free
//   {pricing}      the price sentence from `pricing.line`
// `{name}` never follows "y" or "del" (it would have to be "e Instagram"), and no sentence refers
// back to `{formatsText}` with a pronoun, because its gender differs from channel to channel.
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count} CANALES',
		title: 'Todos tus canales, un solo calendario',
		lead: 'Programa publicaciones y videos en {count} redes, dale a cada una su propia versión y descubre qué funcionó. Algunas redes tienen que aprobar nuestra aplicación antes de que los clientes puedan conectarlas; las abrimos a medida que llegan las aprobaciones.',
		// The mark on each channel's card.
		availableNow: 'Ya disponible',
		openingSoon: 'Próximamente',
		band: {
			title: 'Una publicación, todos los canales',
			text: 'Conecta tus canales y programa tu primera publicación en minutos. Es gratis hasta {free} canales.'
		},
		faq: [
			{
				question: '¿Qué canales puedo conectar hoy?',
				answer: [
					'{names} ya están disponibles. Los demás se abrirán a medida que cada red apruebe nuestra aplicación; en sus páginas puedes ver en qué punto están.'
				]
			},
			{
				question: '¿Por qué una red tiene que aprobar PostMovo?',
				answer: [
					'Muchas redes revisan las aplicaciones antes de permitirles publicar en nombre de sus usuarios. Solo abrimos uno de esos canales cuando la revisión ha terminado, para que lo que conectes funcione tal como lo describimos.'
				]
			},
			{
				question: '¿Puedo publicar el mismo contenido en varios canales?',
				answer: [
					'Sí. Escribe una publicación, elige los canales y dale a cada uno su propio texto, sus archivos multimedia y sus ajustes antes de programar.'
				]
			},
			{
				question: '¿Cuánto cuesta cada canal?',
				answer: ['{pricing}']
			},
			{
				question: '¿Falta alguna red?',
				answer: [
					'Pídela desde el cuadro de diálogo para conectar canales, dentro de la aplicación.'
				]
			}
		]
	},
	page: {
		title: 'Programador de {name}: {formatsText}',
		lead: 'Programa {formatsText} de {name} en bloque, deja que tu agente de IA redacte los borradores y gestiona todos los comentarios desde un solo panel. PostMovo combina la redacción con IA y estadísticas reales, para que tu canal de {name} siga activo sin que tengas que estar pendiente.',
		leadPublish:
			'Programa {formatsText} de {name} en bloque, deja que tu agente de IA redacte los borradores y míralo todo en un calendario junto a tus demás canales. Tu canal de {name} sigue activo sin que tengas que estar pendiente.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: 'Ya disponible',
		opensWhenApproved: 'Se abrirá cuando {name} apruebe nuestra aplicación',
		// Names the four cards under the headline for screen readers.
		cardsLabel: 'Funciones para {name}',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: 'Programa publicaciones de {name} en bloque',
				text: 'En minutos, pon en cola un mes entero de {formatsText}. Dale a {name} sus propios horarios de publicación y PostMovo mantiene el canal activo, sin recordatorios ni prisas de última hora.'
			},
			planner: {
				title: 'Planificador de contenido para {name} con IA',
				text: 'Pídele a Claude, ChatGPT o Codex una semana de publicaciones para {name}. Escriben los textos con tu voz y los dejan en tu calendario como borradores, listos para revisar.'
			},
			inbox: {
				title: 'Responde todos los comentarios de {name} desde una sola bandeja',
				text: 'Deja de saltar de pestaña en pestaña. Lee y responde los comentarios de {name} dentro de PostMovo, con respuestas guardadas y un filtro para los que te necesitan.'
			},
			everyNetwork: {
				title: 'Publica en {name} y en todas las demás redes',
				text: 'Escribe una sola vez y dale a {name} y a tus otros canales su propia versión de la misma publicación, cada una con su texto, sus archivos multimedia y sus ajustes.'
			},
			analytics: {
				title: 'Estadísticas de {name} que sí ayudan',
				text: 'Descubre qué publicaciones de {name} generan visualizaciones e interacción, compáralas de forma justa y programa más de lo que ya funciona.'
			},
			teams: {
				title: 'Pensado para equipos',
				text: 'Invita a tus compañeros y decide quién escribe las publicaciones de {name} y quién las aprueba.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title:
				'Planifica, programa publicaciones en {name} y aumenta la interacción, todo en una sola aplicación',
			text: 'Un programador de {name} debería hacer algo más que publicar a tiempo. PostMovo reúne tu agente de IA, un calendario de contenido compartido, una bandeja de comentarios y cifras reales, para que todo tu flujo de marketing en {name} quepa en una ventana en lugar de cinco.',
			textPublish:
				'Un programador de {name} debería hacer algo más que publicar a tiempo. PostMovo reúne tu agente de IA, un calendario de contenido compartido y aprobaciones en equipo, para que todo tu flujo de trabajo en {name} quepa en una ventana en lugar de cinco.',
			allInOne: {
				title: 'La herramienta de marketing todo en uno para {name}',
				text: 'Programa {formatsText} con un calendario semanal o mensual, redacta los textos con IA y aprueba con tu equipo, todo desde una sola ventana pensada para equipos que de verdad publican.'
			},
			ai: {
				title: 'Impulsa con IA la creación de contenido para {name}',
				text: 'Se acabó el cuadro de texto vacío. Conecta Claude, ChatGPT o Codex mediante MCP y escribirán textos para {name} con tu tono y los cargarán en tu calendario de contenido, listos para programar o revisar.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: 'Publica tu contenido de {name} en todas las redes',
				text: 'Escribe una publicación y publícala en {names} con un solo clic. Cada red recibe su propio texto, sus archivos multimedia y sus ajustes.'
			},
			approvals: {
				title: 'Aprobaciones en equipo, sin hojas de cálculo',
				text: 'Invita a editores, revisores y clientes. Decide quién escribe las publicaciones de {name} y quién las aprueba, y deja de perseguir el visto bueno por chat.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: 'Descubre qué funciona en {name}',
				text: 'Mira las visualizaciones y la interacción de cada publicación, ordénalas para ver cuáles funcionaron y programa más como esas.'
			},
			inbox: {
				title: 'Todo en una sola bandeja',
				text: 'Mantén {name} junto a los canales donde tu audiencia te responde y contesta los comentarios desde una sola bandeja.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt:
				'Planifica las publicaciones de {name} de la próxima semana sobre nuestro menú de primavera y prográmalas en los próximos horarios libres.',
			reply: 'Redacté cinco publicaciones para {name} y las añadí a tu cola, de lunes a viernes.',
			firstPost: 'Llegó la primavera y, con ella, nuestro nuevo menú 🌸',
			secondPost: 'Detrás de cámaras: nuestra primera sesión de fotos al amanecer'
		},
		limits: {
			title: 'Límites de caracteres y archivos en {name}',
			text: 'Lo que cabe en una publicación de {name}. PostMovo revisa cada publicación con estos límites antes de programarla.',
			rows: {
				text: 'Caracteres',
				images: 'Imágenes por publicación',
				video: 'Video',
				comments: 'Comentarios en PostMovo',
				insights: 'Datos en Estadísticas',
				deletes: 'Eliminar una publicación enviada'
			},
			yes: 'Sí',
			no: 'No',
			all: 'Todos los límites de archivos'
		},
		band: {
			title: '{name} sin complicaciones',
			text: 'Redacta con antelación un mes de publicaciones para {name} y prográmalas para que salgan en el momento justo. Así te queda más tiempo para lo que te gusta.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: '¿Cómo configuro publicaciones automáticas en {name} con PostMovo?',
				answer:
					'Conecta tu cuenta de {name} en Canales, define sus horarios de publicación y añade publicaciones a la cola de {name}. Cada una ocupa el siguiente horario libre y PostMovo la publica a esa hora.'
			},
			bulk: {
				question: '¿Cómo programo varias publicaciones de {name} a la vez?',
				answer:
					'Añade todas las publicaciones que quieras a la cola de {name} o arrastra borradores al calendario. También puedes pedirle a tu agente de IA que planifique y programe una semana entera con una sola petición.'
			},
			formats: {
				question: '¿Qué puedo publicar en {name}?',
				answer:
					'{formats}. El editor de publicaciones muestra los ajustes que admite {name} y comprueba los límites de longitud y de archivos multimedia antes de que programes.'
			},
			available: {
				question: '¿{name} ya está disponible?',
				answerOpen: 'Sí. Ya puedes conectar {name}.',
				answerDraft:
					'Sí. Ya puedes conectar {name}. Mientras {name} revisa la publicación directa, tus publicaciones llegan como borradores a tu bandeja de {name} y las publicas desde la app.',
				answerLater:
					'{name} estará disponible para los clientes cuando {name} apruebe nuestra aplicación. Empieza gratis ahora con {open} y conecta {name} cuando se abra.'
			},
			free: {
				question: '¿Hay un programador de {name} gratis?',
				answer: '{pricing}'
			},
			analytics: {
				question: '¿Qué estadísticas de {name} muestra PostMovo?',
				answer:
					'Las visualizaciones, la interacción y los cambios de seguidores de tu canal de {name} y de cada publicación, con un informe que puedes exportar.'
			},
			assistant: {
				question: '¿Puedo programar publicaciones en {name} desde Claude u otro asistente de IA?',
				answer:
					'Sí. Conecta tu asistente al servidor MCP de PostMovo y pídele que redacte o programe publicaciones para {name}. Todo aparece en tu calendario, donde puedes revisarlo antes.'
			},
			api: {
				question: '¿PostMovo tiene una API pública para programar en {name}?',
				answer:
					'Sí. La API REST, el SDK y la CLI crean y programan publicaciones de {name} igual que la aplicación, y los webhooks te avisan cuando se publican.'
			}
		}
	}
};

export default channels;
