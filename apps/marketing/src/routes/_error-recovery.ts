export interface ErrorRecoveryTexts {
	/** `[square brackets]` mark the accented words, as in every heading of the site. */
	title: string;
	description: string;
	home: string;
	help: string;
}

export const marketingErrorRecovery = {
	label: 'Page not found',
	illustration: '/assets/brand/not-found.svg',
	homeHref: '/',
	helpHref: '/docs'
} as const;

/** The not-found page in every site language, by URL prefix. */
export const errorRecoveryTexts: Readonly<Record<'en' | (string & {}), ErrorRecoveryTexts>> = {
	en: {
		title: 'This page has [flown off]',
		description: 'The link may be old or mistyped.',
		home: 'Back home',
		help: 'Help centre'
	},
	'zh-tw': {
		title: '這個頁面[飛走了]',
		description: '連結可能已失效，或網址輸入有誤。',
		home: '回首頁',
		help: '說明中心'
	},
	'zh-cn': {
		title: '这个页面[飞走了]',
		description: '链接可能已失效，或网址有误。',
		home: '回到首页',
		help: '帮助中心'
	},
	ja: {
		title: 'ページが[飛んでいきました]',
		description: 'リンクが古いか、URLが間違っている可能性があります。',
		home: 'ホームに戻る',
		help: 'ヘルプセンター'
	},
	ko: {
		title: '페이지가 [날아가 버렸어요]',
		description: '오래된 링크이거나 주소가 잘못되었을 수 있습니다.',
		home: '홈으로',
		help: '도움말 센터'
	},
	es: {
		title: 'Esta página ha [salido volando]',
		description: 'Puede que el enlace sea antiguo o esté mal escrito.',
		home: 'Volver al inicio',
		help: 'Centro de ayuda'
	},
	'pt-br': {
		title: 'Esta página [saiu voando]',
		description: 'O link pode ser antigo ou ter sido digitado errado.',
		home: 'Voltar ao início',
		help: 'Central de ajuda'
	},
	de: {
		title: 'Diese Seite ist [davongeflogen]',
		description: 'Der Link ist vielleicht veraltet oder falsch geschrieben.',
		home: 'Zur Startseite',
		help: 'Hilfe-Center'
	},
	fr: {
		title: 'Cette page s’est [envolée]',
		description: 'Le lien est peut-être ancien ou mal saisi.',
		home: 'Retour à l’accueil',
		help: 'Centre d’aide'
	}
};
