import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'PostMovoの料金：{essentialsChannels}チャンネルで月額{price}から',
		description:
			'Essentialsは{essentialsChannels}チャンネルで月額{essentials}、Teamは{teamChannels}チャンネルで{team}、Agencyは{agencyChannels}チャンネルで{agency}。最初の{trial}日間は無料、年払いなら{months}か月分お得です。'
	},
	// One sentence other pages quote when they mention the price.
	line: 'プランは{essentialsChannels}チャンネルで月額{price}、年払いなら年額{yearly}からです。どのプランも最初の{trial}日間は無料です。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'すべてのチャンネルを[定額]で',
		text: '必要なチャンネル数に合うプランを選ぶだけです。すべてのSNS、キュー、AIエージェントがどのプランでも使え、最初の{trial}日間は無料です。'
	},
	controls: {
		plans: 'プラン',
		channels: '{count}チャンネル',
		billing: 'お支払いサイクル',
		monthly: '月払い',
		yearly: '年払い',
		save: '{months}か月分お得'
	},
	plans: {
		recommended: 'おすすめ',
		perMonth: '/月',
		billedYearly: '年払いで{total}',
		billedMonthly: '月払い',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{plan}プランで{cta}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'有料プランはまもなく始まります。それまでは、新しいアカウントを{free}チャンネルまで無料で使え、Teamもカード登録なしで{trial}日間試せます。',
		note: '登録、チャンネルの接続、投稿の作成は無料で、カードも不要です。プランは、最初の投稿を公開するときに選びます。',
		essentials: {
			name: 'Essentials',
			tagline: 'いくつかのチャンネルに1人で投稿する方に。',
			listLabel: '含まれる機能：',
			features: [
				'{essentialsChannels}チャンネル',
				'Xを含むすべてのSNS',
				'予約投稿とスレッドが無制限',
				'Xへの投稿は月{essentialsPosts}件',
				'アイデア無制限',
				'インサイト',
				'コミュニティ受信トレイ',
				'API、MCP、CLI（APIキー{essentialsKeys}個）',
				'メディア容量{essentialsStorage}',
				'1ユーザー'
			],
			cta: '始める'
		},
		team: {
			name: 'Team',
			tagline: '一緒に計画、レビュー、公開するチームの方に。',
			listLabel: 'Essentialsのすべてに加えて：',
			features: [
				'{teamChannels}チャンネル',
				'チームメンバー無制限',
				'アクセス権限',
				'投稿の承認',
				'複数のワークスペース',
				'Xへの投稿は月{teamPosts}件',
				'APIキー{teamKeys}個と、より多くのAPIリクエスト',
				'メディア容量{teamStorage}'
			],
			cta: '始める'
		},
		agency: {
			name: 'Agency',
			tagline: '多くのチャンネルを運用する代理店やブランドの方に。',
			listLabel: 'Teamのすべてに加えて：',
			features: [
				'{agencyChannels}チャンネル',
				'Xへの投稿は月{agencyPosts}件',
				'APIキー{agencyKeys}個と、最も多いAPIリクエスト',
				'メディア容量{agencyStorage}'
			],
			cta: '始める'
		}
	},
	compare: {
		title: 'プランごとの機能を比較',
		lede: 'すべてのSNS、AIエージェント、API、受信トレイ、インサイトは、どのプランでも使えます。違うのは、チャンネル、人数、ワークスペースの数です。',
		feature: '機能',
		from: '月額{price}',
		included: '利用可',
		notIncluded: '利用不可',
		values: {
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
					networks: 'Xを含むすべてのSNS',
					posts: '予約投稿とスレッド',
					xPosts: 'Xへの月間投稿数',
					calendar: 'ドラッグ＆ドロップ対応のカレンダー',
					queue: 'チャンネルごとのキューと投稿時間',
					versions: 'チャンネルごとの投稿バージョン',
					firstComment: '最初のコメントの予約',
					shortLinks: 'クリック計測つき短縮リンク',
					groups: 'チャンネルグループ',
					media: 'メディア容量'
				}
			},
			community: {
				name: 'コミュニティ',
				rows: {
					inbox: '1つの受信トレイでコメントに返信',
					xReplies: 'Xから読み込む返信の月間件数',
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
					apiRequests: '月間APIリクエスト数（全チャンネル接続時）',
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
					'登録、チャンネルの接続、投稿の作成は無料です。投稿の公開も最初の{trial}日間は無料で、その後のプランは{essentialsChannels}チャンネルで月額{price}からです。'
				]
			},
			{
				question: '無料トライアルはありますか？',
				answer: [
					'はい。どのプランも最初の{trial}日間は無料です。カードはプランを選ぶときに登録しますが、その日の請求はなく、最初のお支払いの前にメールでお知らせします。それまでに解約すれば、費用はかかりません。'
				]
			},
			{
				question: '何が1チャンネルとして数えられますか？',
				answer: [
					'投稿先のアカウント1つが1チャンネルです。YouTubeチャンネル、TikTokアカウント、Facebookページが、それぞれ1つに数えられます。YouTubeチャンネルが3つあれば、3チャンネルです。'
				]
			},
			{
				question: 'どのプランを選べばよいですか？',
				answer: [
					'Essentialsは、{essentialsChannels}チャンネルまでを1人で使う方向けです。Teamは{teamChannels}チャンネルまで使え、無制限のチームメンバー、アクセス権限、投稿の承認、複数のワークスペースが加わります。Agencyは、同じ機能を{agencyChannels}チャンネルまで使えます。'
				]
			},
			{
				question: 'チャンネルを増やしたくなったら？',
				answer: [
					'「設定」からいつでも上のプランに切り替えられます。お支払いは、残り期間分の差額だけです。'
				]
			},
			{
				question: 'あとからチャンネルを入れ替えられますか？',
				answer: [
					'はい。いつでも接続を解除して、別のチャンネルを接続できます。数えるのは、同時に接続しているチャンネルだけです。'
				]
			},
			{
				question: '投稿数に上限はありますか？',
				answer: [
					'上限があるのはXだけです。Xでは投稿1件ごとに料金がかかるためです。Xへの投稿は、Essentialsが月{essentialsPosts}件、Teamが{teamPosts}件、Agencyが{agencyPosts}件、トライアル中は{trialPosts}件までです。リンク付きの投稿はXの料金が高いため、{linkPosts}件{linkPrice}のパックで別売りです。'
				]
			},
			{
				question: 'AIエージェントは含まれていますか？',
				answer: [
					'はい。すべてのプランで使えます。MCPサーバー、CLI、APIに追加料金はかからないので、ClaudeやChatGPTなど、どのエージェントにも予約投稿を任せられます。'
				]
			},
			{
				question: '月払いと年払い、どちらがよいですか？',
				answer: [
					'どちらでも大丈夫です。年払いなら{paid}か月分の料金で1年間使えます。Essentialsは年額{yearly}です。'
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
