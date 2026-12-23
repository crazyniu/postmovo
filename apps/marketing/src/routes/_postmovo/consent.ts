import { telemetryConsentCopy } from '@openpost/telemetry';

// The cookie notice in the site's languages. It is only shown where the law asks for a yes first,
// so it stays out of the texts every page loads.
type ConsentCopy = { [Key in keyof typeof telemetryConsentCopy]: string };

const translations = {
	'zh-tw': {
		title: 'Cookie',
		description:
			'我們使用 Google Analytics 的 Cookie，了解大家如何找到並使用 PostMovo。沒有廣告，也不錄製畫面。',
		allowLabel: '接受',
		offLabel: '拒絕',
		optionsLabel: '更多選項',
		cookielessLabel: '使用無 Cookie 統計',
		cookielessDescription: '不使用分析 Cookie，也不建立個人檔案，只統計基本活動。',
		privacyLabel: '詳細說明',
		closeLabel: '關閉'
	},
	'zh-cn': {
		title: 'Cookie',
		description:
			'我们使用 Google Analytics 的 Cookie，了解大家如何找到并使用 PostMovo。没有广告，也不录制画面。',
		allowLabel: '接受',
		offLabel: '拒绝',
		optionsLabel: '更多选项',
		cookielessLabel: '使用无 Cookie 统计',
		cookielessDescription: '不使用分析 Cookie，也不建立个人档案，只统计基本活动。',
		privacyLabel: '详细说明',
		closeLabel: '关闭'
	},
	ja: {
		title: 'Cookie',
		description:
			'PostMovoがどのように見つけられ、使われているかを知るために、Google AnalyticsのCookieを使います。広告やセッション録画はありません。',
		allowLabel: '同意する',
		offLabel: '拒否する',
		optionsLabel: 'その他の設定',
		cookielessLabel: 'Cookieなしで計測する',
		cookielessDescription:
			'解析Cookieや個人プロファイルを使わずに、基本的な利用状況だけを数えます。',
		privacyLabel: '詳細',
		closeLabel: '閉じる'
	},
	ko: {
		title: '쿠키',
		description:
			'사람들이 PostMovo를 어떻게 찾고 사용하는지 알기 위해 Google Analytics 쿠키를 사용합니다. 광고나 세션 녹화는 없습니다.',
		allowLabel: '수락',
		offLabel: '거부',
		optionsLabel: '옵션 더 보기',
		cookielessLabel: '쿠키 없이 통계 사용',
		cookielessDescription: '분석 쿠키나 개인 프로필 없이 기본적인 활동만 집계합니다.',
		privacyLabel: '자세히',
		closeLabel: '닫기'
	},
	es: {
		title: 'Cookies',
		description:
			'Usamos cookies de Google Analytics para saber cómo se encuentra y se usa PostMovo. Sin anuncios ni grabaciones de sesiones.',
		allowLabel: 'Aceptar',
		offLabel: 'Rechazar',
		optionsLabel: 'Más opciones',
		cookielessLabel: 'Usar analítica sin cookies',
		cookielessDescription:
			'Contamos solo la actividad básica, sin cookies de analítica ni un perfil personal.',
		privacyLabel: 'Detalles',
		closeLabel: 'Cerrar'
	},
	'pt-br': {
		title: 'Cookies',
		description:
			'Usamos cookies do Google Analytics para saber como as pessoas encontram e usam o PostMovo. Sem anúncios nem gravações de sessões.',
		allowLabel: 'Aceitar',
		offLabel: 'Recusar',
		optionsLabel: 'Mais opções',
		cookielessLabel: 'Usar análise sem cookies',
		cookielessDescription:
			'Contamos apenas atividades básicas, sem cookies de análise nem um perfil pessoal.',
		privacyLabel: 'Detalhes',
		closeLabel: 'Fechar'
	},
	de: {
		title: 'Cookies',
		description:
			'Wir nutzen Cookies von Google Analytics, um zu sehen, wie PostMovo gefunden und genutzt wird. Ohne Werbung oder Sitzungsaufzeichnungen.',
		allowLabel: 'Akzeptieren',
		offLabel: 'Ablehnen',
		optionsLabel: 'Weitere Optionen',
		cookielessLabel: 'Analyse ohne Cookies nutzen',
		cookielessDescription:
			'Wir zählen nur grundlegende Aktivitäten, ohne Analyse-Cookies oder persönliches Profil.',
		privacyLabel: 'Details',
		closeLabel: 'Schließen'
	},
	fr: {
		title: 'Cookies',
		description:
			'Nous utilisons les cookies de Google Analytics pour savoir comment PostMovo est trouvé et utilisé. Sans publicité ni enregistrement de session.',
		allowLabel: 'Accepter',
		offLabel: 'Refuser',
		optionsLabel: 'Plus d’options',
		cookielessLabel: 'Mesurer sans cookies',
		cookielessDescription:
			'Nous comptons seulement l’activité de base, sans cookies de mesure ni profil personnel.',
		privacyLabel: 'Détails',
		closeLabel: 'Fermer'
	}
} satisfies Record<string, ConsentCopy>;

const isTranslated = (locale: string): locale is keyof typeof translations =>
	Object.hasOwn(translations, locale);

export const consentCopy = (locale: string): ConsentCopy =>
	isTranslated(locale) ? translations[locale] : telemetryConsentCopy;
