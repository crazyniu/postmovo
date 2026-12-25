import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are.
const home: typeof en = {
	meta: {
		title: 'SNS予約投稿・一括投稿ツール（{trial}日間無料） - PostMovo',
		description:
			'{count}のSNSへの投稿や動画を、1つのカレンダーからまとめて予約。自分の手でも、ChatGPTやClaude経由でも使えます。最初の{trial}日間は無料です。'
	},
	hero: {
		title: 'SNSの予約投稿を、[ひとつの場所で]',
		sub: '一度書いた投稿を{count}のSNSに予約して、コメントに返信し、成果を確認。自分で進めても、ChatGPTやClaudeに任せてもかまいません。',
		cta: '無料で始める',
		note: '最初の{trial}日間は無料',
		channelsLabel: '対応チャンネル'
	},
	film: {
		watch: '動画を見る',
		title: '{seconds}秒でわかるPostMovo',
		description:
			'ナレーションのない短い動画です。投稿を一度書き、SNSごとに調整し、すべてを1つのカレンダーから配信。動画の予約もコメントへの返信もAIアシスタントに任せられ、スマートフォンからも操作できます。成果を確認でき、自分のサーバーでも動かせます。'
	},
	core: {
		heading: '主な機能',
		learnMore: '詳しく見る',
		publish: {
			label: '公開',
			title: '1週間を計画して、予定どおりに公開',
			text: 'すべての投稿を1つのカレンダーで確認できます。チャンネルごとにキューと投稿時間を決めておけば、PostMovoが時間どおりに公開します。'
		},
		create: {
			label: '作成',
			title: 'アイデアをすべて残して、良いものを投稿に',
			text: 'アイデアは思いついたその場で保存。タグを付けておき、準備ができたら投稿に仕上げられます。'
		},
		community: {
			label: '受信箱',
			title: 'コメントへの返信を1か所で',
			text: '各チャンネルのコメントを1つのリストで読んで返信できます。毎週のように届く質問には、定型返信が使えます。'
		},
		insights: {
			label: '分析',
			title: '効果のあった投稿がわかる',
			text: 'チャンネルと投稿の状況を確認して、うまくいったものを見つけ、必要なときにレポートを書き出せます。'
		}
	},
	more: {
		heading: 'ほかにも',
		collaborate: {
			title: 'コラボレーション',
			text: 'チームを1つのワークスペースに集めて、役割を設定。投稿は承認を待ってから公開できます。'
		},
		agents: {
			title: 'AIアシスタント',
			text: 'ChatGPT、Claude、Cursorなどのアシスタントを接続すると、あなたのワークスペースで投稿の下書きと予約をしてくれます。'
		},
		api: {
			title: 'APIと自動化',
			text: '自動化したいことは、REST API、Webhook、TypeScript SDK、CLI、n8nノードでまとめて対応できます。'
		}
	},
	channels: {
		title: 'お使いのチャンネルを接続'
	},
	assistant: {
		eyebrow: 'MCP・API・エージェント',
		title: '[AIアシスタント]から計画して投稿',
		text: 'PostMovoをChatGPTやClaudeに接続すれば、会話しながら投稿を運用できます。接続するときに、許可するワークスペースを1つにするか、すべてにするかを選べます。',
		askLabel: '質問：',
		ask: '「今月、反応がよかった投稿は？」と聞けば、アシスタントがPostMovoから数字を読み取ります。',
		planLabel: '計画：',
		plan: 'うまくいった内容を、来週の投稿に生かします。',
		postLabel: '投稿：',
		post: '投稿は、設定した時間どおりにキューに入ります。',
		learnMore: '詳しく見る',
		docs: 'ドキュメントを読む',
		chatPrompt: '今週のShortsを3本、YouTube・TikTok・Instagramに予約して。1日1本、18時で。',
		chatReply:
			'完了しました。動画を3本見つけ、SNSごとにキャプションを書いて、月・水・金の18:00に予約しました。YouTubeの分は、PostMovoで承認をお願いします。',
		chatDone: 'PostMovoで予約済み',
		chatApp: {
			using: 'PostMovoを使用中',
			newChat: '新しいチャット',
			search: 'チャットを検索',
			library: 'ライブラリ',
			ask: '質問してみましょう'
		}
	},
	youtube: {
		title: 'YouTubeへの動画も返信も、毎回あなたが承認',
		text: 'PostMovoはYouTube API Servicesを使って、動画を公開し、コメントや数字を表示します。あなたが承認するまで、YouTubeには何も送られません。',
		approve: {
			title: '動画は1本ずつ自分で確認',
			text: 'PostMovoにログインして、動画、タイトル、設定を確認し、自分で予約または公開します。コメントへの返信も、毎回自分で送信します。'
		},
		assistants: {
			title: 'AIやアプリの投稿は承認待ちに',
			text: 'ChatGPT、Claude、API、CLI、n8nがYouTube向けに予約した内容は、あなたがPostMovoで承認するまで公開されません。動画、テキスト、設定が変わったときは、もう一度承認が必要です。'
		},
		data: {
			title: 'データを見せる相手は、あなたが決める',
			text: 'アシスタントやアプリがYouTubeのチャンネル、コメント、数字を見られるのは、あなたが接続を許可した場合だけで、選んだワークスペースに限られます。アクセスはいつでも取り消せます。'
		},
		privacy: 'プライバシーポリシーを読む',
		docs: '承認のしくみを見る'
	},
	resources: {
		eyebrow: 'リソース',
		title: '学ぶ、作る、相談する',
		text: '投稿を良くするためのガイド、PostMovoで開発するためのドキュメント、そして困ったときのサポート。'
	},
	facts: {
		eyebrow: '隠しごとなし',
		title: '数字を先にお見せします',
		text: 'PostMovoでできることと料金を、登録の前にご確認ください。',
		button: '料金を見る',
		networks: 'のSNSに投稿できます',
		assistants: 'のAIアシスタントとエージェントを接続できます',
		trial: '日間、無料で試せます',
		price: '{essentialsChannels}チャンネルの月額（年払いなら年額{yearly}）'
	},
	cta: {
		title: 'SNSの投稿を[予定どおりに]',
		note: '最初の{trial}日間は無料。登録にカードは不要です。'
	},
	faq: {
		title: 'よくある質問',
		items: [
			{
				question: 'PostMovoとは何ですか？',
				answer: [
					'PostMovoはSNSの予約投稿ツールです。投稿を一度書いてチャンネルを選ぶと、それぞれ予定どおりに公開されます。コメントと成果も同じ場所に集まります。',
					'ChatGPTやClaudeなどのAIアシスタントに、投稿の計画・作成・予約を任せることもできます。すべて1つのカレンダーにまとまります。'
				]
			},
			{
				question: 'PostMovoはどのSNSに対応していますか？',
				answer: [
					'PostMovoは{channels}に投稿できます。',
					'現在はこのうち{live}種類（YouTube、Discord、Bluesky、Mastodon、Tumblr、WordPressなど）を接続できます。ほかのSNSも、当社アプリが承認され次第、順次利用できるようになります。'
				]
			},
			{
				question: '同じ内容を複数のSNSに一度に投稿できますか？',
				answer: [
					'はい。投稿を一度書いてチャンネルを選ぶと、PostMovoがチャンネルごとのバージョンを用意します。公開前に、SNSごとにキャプション、メディア、設定を変えられます。'
				]
			},
			{
				question: 'ChatGPTやClaudeなどのAIアシスタントは、PostMovo経由で投稿できますか？',
				answer: [
					'はい。MCPのURL（{mcpUrl}）を1つアシスタントに追加し、PostMovoにログインして、1つまたはすべてのワークスペースへのアクセスを許可します。あとはアシスタントが、チャンネルの一覧表示、投稿の下書き、予約、成果の報告まで行えます。',
					'YouTubeの動画とコメントへの返信は、あなたがPostMovoで承認するまで公開されません。'
				]
			},
			{
				question: 'PostMovoにAPIやWebhookはありますか？',
				answer: [
					'はい。すべてのアカウントで、投稿・メディア・チャンネルを扱うREST API、投稿とチャンネルのイベントを受け取るWebhook、TypeScript SDK、CLI、n8nノードが使えます。',
					'APIで送ったYouTubeの動画や返信も、あなたがPostMovoで承認するまで公開されません。'
				]
			},
			{
				question: 'PostMovoではどんな分析データを見られますか？',
				answer: [
					'「分析」では、投稿とチャンネルごとに表示回数、エンゲージメント、フォロワー数などを確認できます。データは各SNSの公式APIから取得しています。PDFレポートを書き出したり、サマリーを投稿として共有したりできます。'
				]
			},
			{
				question: 'チームで使えますか？',
				answer: [
					'はい。TeamプランとAgencyプランでは、チームメンバーが無制限で、アクセス権限と投稿の承認も使えます。投稿をレビューしてから公開できます。'
				]
			},
			{
				question: 'PostMovoの料金はいくらですか？',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
