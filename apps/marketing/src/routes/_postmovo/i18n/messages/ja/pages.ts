import type en from '../en/pages';

// Browser-tab and search-result texts of the feature and channel pages, and the words for what
// each channel publishes. `{count}`, `{name}`, `{trial}`, `{formats}` and `{formatsText}` are
// filled in by the page; keep them as they are. Formats use each network's own Japanese words
// (リール, ストーリーズ, ショート, ピン; 投票 on X, アンケート on LinkedIn) joined with "・"; `title`
// and `text` are the same in Japanese.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: 'ホーム',
	features: {
		publish: {
			title: 'SNS投稿カレンダーと予約投稿ツール - PostMovo',
			description:
				'ドラッグ＆ドロップのカレンダーで1週間の投稿を計画。チャンネルごとにキューと投稿時間を設定して、すべてのSNSに1か所から公開できます。'
		},
		create: {
			title: 'SNS投稿のアイデア管理ボード - PostMovo',
			description:
				'投稿のアイデアをボードに保存してタグ付け。テンプレートを使い回し、準備ができたら良いアイデアをチャンネルごとのバージョンに仕上げられます。'
		},
		community: {
			title: 'SNSコメント管理の受信トレイ - PostMovo',
			description:
				'各チャンネルのコメントを1つの受信トレイで読んで返信。毎週届く質問には定型返信が使えるので、質問を何日も待たせません。'
		},
		insights: {
			title: 'SNS分析とレポート - PostMovo',
			description:
				'チャンネルの表示回数、エンゲージメント、フォロワー数、再生時間を確認。投稿を並べ替えて効果を見極め、PDFやMarkdownでレポートを書き出せます。'
		},
		collaborate: {
			title: 'SNS運用のチーム共同作業と承認 - PostMovo',
			description:
				'チームを招待して、誰が書き、誰が承認するかを設定。すべての投稿を公開前にレビューできる、共有のワークスペースです。'
		}
	},
	featuresIndex: {
		title: 'SNS管理ツールの機能一覧 - PostMovo',
		description:
			'PostMovoの全機能：投稿カレンダー、アイデアボード、コメントの受信箱、分析とレポート、承認フロー、AIエージェント、API。'
	},
	// The page that lists every channel.
	channels: {
		title: 'SNS一括投稿ツール：{count}のSNSに対応 - PostMovo',
		description:
			'投稿は一度書くだけ。SNSごとに調整して、YouTube、TikTok、Bluesky、Mastodon、Discord、Telegramなどへまとめて予約投稿できます。'
	},
	// The page about the MCP server.
	mcp: {
		title: 'AIエージェント向けSNS用MCPサーバー - PostMovo',
		description:
			'PostMovoのMCPサーバーなら、Claude、ChatGPT、Cursor、Codexなどから予約投稿と公開ができます。URLを貼ってログインするだけ。APIキーは不要です。'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: '{name}予約投稿ツール：{formats} - PostMovo',
		titleShort: '{name}予約投稿ツール（{trial}日間無料） - PostMovo',
		description:
			'{name}の{formatsText}を1つのカレンダーから予約。下書きはAIエージェントに任せられます。最初の{trial}日間は無料。',
		descriptionWithInsights:
			'{name}の{formatsText}を1つのカレンダーから予約。下書きはAIエージェントに任せ、成果は「分析」で確認できます。{trial}日間無料。'
	},
	// What each channel publishes. Sentences use them as "{name}の{formatsText}を…".
	formats: {
		facebook: { title: '投稿・リール・ストーリーズ', text: '投稿・リール・ストーリーズ' },
		instagram: {
			title: '投稿・リール・カルーセル・ストーリーズ',
			text: '投稿・リール・カルーセル・ストーリーズ'
		},
		threads: { title: '投稿・スレッド・カルーセル', text: '投稿・スレッド・カルーセル' },
		linkedin: { title: '投稿・ドキュメント・アンケート', text: '投稿・ドキュメント・アンケート' },
		bluesky: { title: '投稿・スレッド・動画', text: '投稿・スレッド・動画' },
		x: { title: '投稿・スレッド・投票', text: '投稿・スレッド・投票' },
		tiktok: { title: '動画・写真カルーセル', text: '動画・写真カルーセル' },
		youtube: { title: '動画・ショート', text: '動画・ショート' },
		googlebusiness: { title: '最新情報・特典・イベント', text: '最新情報・特典・イベント' },
		pinterest: { title: 'ピン・動画ピン', text: 'ピン・動画ピン' },
		mastodon: { title: '投稿・スレッド', text: '投稿・スレッド' },
		discord: { title: 'チャンネルアナウンス', text: 'チャンネルアナウンス' },
		telegram: { title: 'チャンネル投稿', text: 'チャンネル投稿' },
		slack: { title: 'チャンネルメッセージ', text: 'チャンネルメッセージ' },
		tumblr: { title: 'テキスト・写真・動画', text: 'テキスト・写真・動画' },
		wordpress: { title: 'ブログ記事', text: 'ブログ記事' },
		devto: { title: '記事', text: '記事' },
		nostr: { title: 'ノート・写真', text: 'ノート・写真' },
		twitch: { title: 'チャットメッセージ', text: 'チャットメッセージ' },
		kick: { title: 'チャットメッセージ', text: 'チャットメッセージ' },
		dribbble: { title: 'ショット', text: 'ショット' },
		whop: { title: 'フォーラム投稿', text: 'フォーラム投稿' },
		listmonk: { title: 'メールマガジン', text: 'メールマガジン' },
		pixelfed: { title: '写真・アルバム', text: '写真・アルバム' },
		peertube: { title: '動画', text: '動画' },
		lemmy: { title: 'ディスカッション・リンク・画像', text: 'ディスカッション・リンク・画像' },
		piefed: { title: 'ディスカッション・リンク・画像', text: 'ディスカッション・リンク・画像' }
	}
};

export default pages;
