import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{trial}` and `{year}` are filled in by the page.
// Product, channel and agent names stay in English. Section names used on every page:
// Publish 公開, Create 作成, Community コミュニティ, Insights インサイト, Collaborate コラボレーション.
const shell: typeof en = {
	skipToContent: '本文へスキップ',
	// The button says the current language by its own name; this names the control for screen readers.
	language: '言語',
	nav: {
		home: 'PostMovoホーム',
		primary: 'メインナビゲーション',
		openMenu: 'メニューを開く',
		closeMenu: 'メニューを閉じる',
		login: 'ログイン',
		signup: '{price}で始める',
		pricing: '料金',
		menus: {
			features: '機能',
			integrations: '連携',
			resources: 'リソース'
		},
		features: {
			publish: {
				title: '公開',
				text: 'ドラッグ＆ドロップのカレンダーで投稿を計画・予約'
			},
			create: {
				title: '作成',
				text: 'アイデアをボードに集めて、投稿に仕上げる'
			},
			community: {
				title: 'コミュニティ',
				text: '各チャンネルのコメントに1つの受信トレイで返信'
			},
			insights: {
				title: 'インサイト',
				text: '効果の高い投稿とチャンネルがわかる'
			},
			collaborate: {
				title: 'コラボレーション',
				text: 'チームを招待して、公開前に投稿を承認'
			},
			agents: {
				title: 'AIエージェント',
				text: 'Claude、ChatGPT、Cursorに予約投稿を任せる'
			},
			mcp: {
				title: 'MCPサーバー',
				text: 'URLひとつで、どのMCPクライアントも接続'
			}
		},
		allFeatures: 'すべての機能を見る',
		integrations: {
			channels: 'チャンネル',
			allChannels: 'すべてのチャンネルを見る',
			agents: 'AIエージェント',
			allAgents: 'すべてのAIエージェントを見る',
			developers: '開発者'
		},
		resources: {
			blog: {
				title: 'ブログ',
				text: '予約投稿、AIエージェント、アカウントの伸ばし方のガイド'
			},
			news: {
				title: 'ニュース',
				text: '新しいチャンネルと機能をリリースのたびにお知らせ'
			},
			docs: {
				title: '開発者向けドキュメント',
				text: 'PostMovoをエージェント、スクリプト、アプリに接続'
			},
			mcpSetup: {
				title: 'MCPの設定',
				text: 'AIクライアントごとの手順ガイド'
			},
			support: {
				title: 'サポート',
				text: 'アカウント、お支払い、チャンネルのリクエスト'
			}
		}
	},
	footer: {
		ready: {
			title: 'さっそく始めてみませんか？',
			// Each entry is one line.
			lines: [
				'PostMovoで、SNSでの存在感を高めましょう。',
				'予約投稿も、分析も、フォロワーとの交流も。'
			]
		},
		tagline: '起業家と小さなチームのための、AIエージェント対応SNS予約投稿ツール。',
		columns: {
			features: '機能',
			channels: 'チャンネル',
			agents: 'AIエージェント',
			resources: 'リソース',
			company: '会社情報'
		},
		links: {
			blog: 'ブログ',
			news: 'ニュース',
			docs: 'ドキュメント',
			n8n: 'n8nノード',
			sdk: 'TypeScript SDK',
			pricing: '料金',
			contact: 'お問い合わせ',
			terms: '利用規約',
			privacy: 'プライバシーポリシー',
			refunds: '返金ポリシー',
			dataDeletion: 'データの削除'
		},
		// Japanese sites keep this line in English.
		rights: '© {year} PostMovo. All rights reserved.'
	},
	cta: {
		title: 'さっそく始めてみませんか？',
		text: 'チャンネルを接続すれば、数分で最初の投稿を予約できます。最初の{trial}日間は無料です。',
		button: '{price}で始める'
	}
};

export default shell;
