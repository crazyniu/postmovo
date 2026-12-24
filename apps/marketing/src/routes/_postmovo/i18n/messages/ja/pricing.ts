import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`): keep them as they are. Prices arrive with their currency sign ("$5"), so
// never type a number or a sign next to one. Essentials and Team stay in English; the Free plan
// is 無料プラン in running text.
const pricing: typeof en = {
	meta: {
		title: 'PostMovoの料金：{free}チャンネルまで無料、以降は1チャンネル{price}',
		description:
			'PostMovoは{free}チャンネルまで無料です。以降は1チャンネルあたり月額で、Essentialsが{essentials}、Teamが{team}。年払いなら{months}か月分お得です。'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovoは{free}チャンネルまで無料です。有料プランは1チャンネルあたり月額{price}から、年払いなら{yearly}からです。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'チャンネル数で決まる[料金]',
		text: '{free}チャンネルまでは無料で始められます。それ以降は接続したチャンネル数に応じた料金で、チャンネルを増やすほど追加分の単価が下がります。'
	},
	controls: {
		plans: 'プラン',
		channelCount: 'チャンネル数',
		fewer: 'チャンネルを減らす',
		more: 'チャンネルを増やす',
		oneChannel: '1チャンネル',
		channels: '{count}チャンネル',
		billing: 'お支払いサイクル',
		monthly: '月払い',
		yearly: '年払い',
		save: '{months}か月分お得'
	},
	plans: {
		recommended: 'おすすめ',
		freeSub: '{free}チャンネルまで',
		perMonth: '/月',
		billedYearly: '年払いで{total}',
		billedMonthly: '月払い',
		// Read by screen readers on each card's button: "Teamプランで始める".
		ctaLabel: '{plan}プランで{cta}',
		note: 'すべてのアカウントは無料プランから始まります。Teamはカード登録なしで{trial}日間、無料で試せます。チャンネルを増やしたいときや、チームを招待したいときは、アプリ内でアップグレードできます。',
		free: {
			name: '無料',
			tagline: 'まず使い始めて、気になるチャンネルをすべて試したい方に。',
			listLabel: '含まれる機能：',
			features: [
				'{free}チャンネルまで（Xは対象外）',
				'カレンダーとキューでの予約',
				'1チャンネルにつき予約投稿{posts}件',
				'予約スレッド1件',
				'アイデア{ideas}件、タグとテンプレート',
				'コミュニティ受信トレイ',
				'インサイト',
				'MCP経由のAIエージェント',
				'REST API、CLI、SDK（APIキー1個）',
				'1ユーザー'
			],
			cta: '無料で始める'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'より多くのチャンネルに投稿するクリエイターや事業者の方に。',
			listLabel: '無料プランのすべてに加えて：',
			features: [
				'契約した数だけのチャンネル',
				'Xチャンネル',
				'予約投稿、スレッド、アイデアが無制限',
				'チャンネルグループ',
				'1ユーザー',
				'APIキー{essentialsKeys}個と、より多くのAPIリクエスト'
			],
			cta: '始める'
		},
		team: {
			name: 'Team',
			tagline: '一緒に計画、レビュー、公開するチームや代理店の方に。',
			listLabel: 'Essentialsのすべてに加えて：',
			features: [
				'チームメンバー無制限',
				'アクセス権限',
				'投稿の承認',
				'複数のワークスペース',
				'APIキー{teamKeys}個と、最も多いAPIリクエスト'
			],
			cta: '始める'
		}
	},
	volume: {
		title: 'チャンネルを増やすほど単価が下がります',
		text: '最初のチャンネルには通常料金がかかります。{first}チャンネルを超えると、追加するチャンネルはどれも割安になるので、規模が大きくなるほど1チャンネルあたりの平均単価が下がります。表の料金は、月払いの場合の1チャンネルあたりの月額です。年払いなら{months}か月分が無料になります。',
		channels: 'チャンネル数',
		each: '1チャンネル{price}'
	},
	compare: {
		title: 'プランごとの機能を比較',
		lede: 'AIエージェント、API、受信トレイ、インサイトはすべてのプランで使えます。有料プランでは、チャンネル数、公開まわりの機能、チームでの共同作業が加わります。',
		feature: '機能',
		from: '1チャンネル月額{price}',
		included: '利用可',
		notIncluded: '利用不可',
		values: {
			upTo: '最大{free}',
			perChannel: 'チャンネル単位で課金',
			unlimited: '無制限',
			several: '複数'
		},
		groups: {
			create: {
				name: '作成',
				rows: {
					ideas: 'アイデアボード',
					tags: 'タグ',
					templates: '投稿テンプレート',
					drafts: '下書き'
				}
			},
			publish: {
				name: '公開',
				rows: {
					channels: 'チャンネル',
					xChannels: 'Xチャンネル',
					posts: '1チャンネルあたりの予約投稿数',
					threads: '予約スレッド数',
					calendar: 'ドラッグ＆ドロップ対応のカレンダー',
					queue: 'チャンネルごとのキューと投稿時間',
					versions: 'チャンネルごとの投稿バージョン',
					firstComment: '最初のコメントの予約',
					shortLinks: 'クリック計測つき短縮リンク',
					groups: 'チャンネルグループ',
					media: 'メディアライブラリ'
				}
			},
			community: {
				name: 'コミュニティ',
				rows: {
					inbox: '1つの受信トレイでコメントに返信',
					savedReplies: '定型返信',
					score: 'コメントスコア'
				}
			},
			insights: {
				name: 'インサイト',
				rows: {
					insights: 'チャンネルと投稿のインサイト',
					reports: 'PDF・Markdownレポート',
					goal: '投稿目標と連続記録'
				}
			},
			collaborate: {
				name: 'コラボレーション',
				rows: {
					users: 'ユーザー数',
					access: 'アクセス権限',
					approval: '投稿の承認',
					workspaces: 'ワークスペース'
				}
			},
			agents: {
				name: 'AIエージェントと開発者',
				rows: {
					mcp: 'Claude、ChatGPT、Cursorなどに対応するMCPサーバー',
					api: 'REST APIとTypeScript SDK',
					apiKeys: '1人あたりのAPIキー',
					apiRequests: '1チャンネルあたりの月間APIリクエスト数（10チャンネルまで加算）',
					cli: 'CLIとn8nノード',
					webhooks: 'Webhook'
				}
			},
			support: {
				name: 'サポート',
				rows: {
					email: 'メールサポート'
				}
			}
		}
	},
	faq: {
		title: 'よくある質問',
		items: [
			{
				question: 'PostMovoは無料ですか？',
				answer: [
					'はい。無料プランでは、{free}チャンネルまで接続して、費用なしで投稿を予約できます。有料プランは1チャンネルあたり月額{price}から、年払いなら{yearly}からです。'
				]
			},
			{
				question: '無料トライアルはありますか？',
				answer: [
					'はい。どのアカウントでも、Teamプランの{trial}日間トライアルを、アプリ内から1回だけ、カードなしで始められます。終了後は無料プランに戻ります。チャンネルの接続はそのまま残り、最初の{free}チャンネルを超える分は、アップグレードするまでロックされます。'
				]
			},
			{
				question: '何が1チャンネルとして数えられますか？',
				answer: [
					'投稿先のアカウント1つが1チャンネルです。YouTubeチャンネル、TikTokアカウント、Facebookページが、それぞれ1つに数えられます。YouTubeチャンネルが3つあれば、3チャンネルです。'
				]
			},
			{
				question: 'チャンネルが増えると料金はどう変わりますか？',
				answer: [
					'最初の{first}チャンネルには通常料金がかかり、それ以降のチャンネルはどれも割安になります。このページの表に、チャンネル数の区分ごとの料金を載せています。'
				]
			},
			{
				question: '月払いと年払い、どちらがよいですか？',
				answer: [
					'どちらでも大丈夫です。年払いなら{paid}か月分の料金で1年間使えます。Essentialsの1チャンネルは、月払いの{price}に対して月あたり{yearly}になります。'
				]
			},
			{
				question: 'EssentialsとTeamの違いは何ですか？',
				answer: [
					'Essentialsは1人で使う方向けです。Teamでは、無制限のチームメンバー、アクセス権限、投稿の承認、複数のワークスペースが加わります。'
				]
			},
			{
				question: 'あとからチャンネルを追加・削除できますか？',
				answer: ['はい。プランのチャンネル数はいつでも増減でき、料金はその数に合わせて変わります。']
			},
			{
				question: 'AIエージェントは含まれていますか？',
				answer: [
					'はい。無料プランを含むすべてのプランで使えます。MCPサーバー、CLI、APIに追加料金はかからないので、ClaudeやChatGPTなど、どのエージェントにも予約投稿を任せられます。'
				]
			},
			{
				question: '売上税やVATは誰が処理しますか？',
				answer: [
					'お支払いは当社の販売代理店（リセラー）が処理し、売上税やVATにも対応します。解約は「設定」からいつでもできます。'
				]
			},
			{
				question: '返金はできますか？',
				answer: ['はい。条件と手続きは、下記の返金ポリシーで説明しています。']
			}
		]
	},
	refund: '返金ポリシーを読む'
};

export default pricing;
