import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'PostMovo MCPサーバー',
		title: 'AIエージェントのためのSNS向けMCPサーバー',
		bullets: [
			'Claude、ChatGPT、Cursor、Codexなど、あらゆるMCPクライアントに対応',
			'頼むだけで{count}のSNSに予約投稿・公開',
			'プロンプト1つとブラウザでのログインだけ。APIキーは不要'
		],
		cta: '始める',
		docs: 'ドキュメントを読む',
		note: 'PostMovo MCPを使うと、AIエージェントがModel Context Protocolを通じてあなたのPostMovoアカウントを利用できます。必ず人が確認に加わるようにしてください。[AIエージェント別ガイド]もご覧ください。'
	},
	what: {
		title: 'SNS向けMCPサーバーとは？',
		text: 'SNS向けMCPサーバーを使うと、AIアシスタントがあなたの代わりに投稿できます。PostMovoのサーバーはチャンネル、投稿、メディア、コメント、数値をツールとして提供するので、頼むだけでClaude、ChatGPT、Cursorが下書き、予約、公開まで行います。',
		ask: {
			title: '普段の言葉で頼むだけ',
			text: '何をいつ投稿するかをAIに伝えるだけ。文章の作成から予約、公開まで任せられます。'
		},
		networks: {
			title: '{count}のSNSへ一度に投稿',
			text: '1つの会話からYouTube、TikTok、Instagram、LinkedIn、Xなどに投稿できます。'
		},
		connect: {
			title: 'プロンプトで一度つなぐだけ',
			text: 'インストールは不要。ChatGPT、Claude、Cursor、Codexにプロンプトを1つ渡してログインします。'
		},
		schedule: {
			title: '先の予定まで予約',
			text: '1週間分の内容と時間をAIに考えてもらえば、PostMovoが予定どおりに公開します。'
		},
		results: {
			title: '結果とコメント',
			text: 'AIは投稿の数値と受信箱のコメントを読み、返信もできます。'
		},
		account: {
			title: 'あなたのアカウントの中で完結',
			text: '接続には自分のPostMovoアカウントでログインします。1つのワークスペースだけでも、すべてでも許可できます。'
		}
	},
	tools: {
		title: 'PostMovo MCPでできること',
		text: 'AIが使えるツールの一覧です。読み取り専用では内容の確認ができ、フルアクセスでは投稿を変更したりSNSに送信したりするツールも使えます。',
		tool: 'ツール',
		does: 'できること',
		readOnly: '読み取り専用',
		full: 'フルアクセス',
		yes: 'はい',
		no: 'いいえ',
		reference: '詳しい説明は[ツールリファレンス]をご覧ください。',
		list: {
			list_workspaces: '利用できるワークスペースを一覧表示',
			list_accounts: '接続済みのチャンネルを一覧表示',
			list_posts: 'ステータスや日付で投稿を検索',
			get_post: '投稿とその各バージョンを読み取り',
			validate_post: '各SNSのルールに合っているか投稿を確認',
			suggest_next_slot: '次に空いている投稿時間を検索',
			get_post_metrics: '投稿の数値を読み取り',
			list_inbox: '受信箱のコメントを読み取り',
			create_post: '新しい下書きを保存',
			set_post_variants: 'チャンネルごとのバージョンを作成',
			upload_media_from_url: 'リンクからメディアを追加',
			add_post_to_queue: '投稿をチャンネルのキューに追加',
			schedule_post: '投稿を指定の時間に予約',
			publish_post_now: '投稿を今すぐ公開',
			retry_failed_variants: 'SNSに拒否されたバージョンを再試行',
			reply_to_comment: 'コメントに返信',
			pause_channel_queue: 'チャンネルのキューを一時停止'
		}
	},
	connect: {
		title: 'AIエージェントをPostMovo MCPサーバーに接続する方法',
		text: 'プロンプトを1つ貼り付けてログインし、あとは頼むだけ。数分で終わります。',
		promptTitle: 'このプロンプトをエージェントに渡す',
		promptText: 'どのエージェントでも同じプロンプトです。秘密の情報は含まれていません。',
		promptLabel: 'セットアップ用プロンプト',
		linkText: 'アドレスの入力だけを求められた場合は、このリンクを貼り付けてください。',
		linkLabel: 'PostMovo MCPリンク',
		signInTitle: 'ログインしてアクセスを許可',
		signInText:
			'クライアントがブラウザでPostMovoのログイン画面を開きます。ワークスペースを選んで「アクセスを許可」を押し、「接続済みのチャンネルを一覧にして」と頼んで接続を確認しましょう。',
		points: [
			'APIキーのコピーは不要',
			'1つのワークスペースでも、すべてでも',
			'PostMovoからいつでも取り消し可能'
		],
		steps: [
			'セットアップ用プロンプトをコピーします。',
			'エージェントに貼り付けます。サーバーを追加するか、クリックする場所を教えてくれます。',
			'求められたらPostMovoにログインし、アクセスを許可します。',
			'エージェントに投稿を頼みます。まずは下書きから始めましょう。'
		],
		setUp: '{name}を設定',
		taglines: {
			claude: 'ウェブ、デスクトップ、スマホのClaudeに頼んで、投稿の計画と予約ができます。',
			chatgpt: 'ChatGPTの会話から下書き、予約、公開ができます。',
			cursor: 'リリースしたばかりの機能を、開発したエディタからそのまま告知できます。'
		}
	},
	clients: {
		title: 'クライアント別の導入方法',
		text: 'ほとんどのクライアントで同じリンクを使います。各ガイドに詳しい手順と、接続できないときの対処法があります。',
		client: 'クライアント',
		where: '追加する場所',
		setup: '設定',
		guide: '{name}のガイド',
		guidesTitle: 'エージェント別の設定ガイド',
		surfaces: {
			chatgpt: 'ChatGPTのカスタムコネクタ',
			claude: 'ウェブ、デスクトップ、スマホ共通のカスタムコネクタ',
			codex: 'config.tomlのリモートMCP',
			'claude-code': 'ターミナルのコマンド1つ',
			cursor: 'Cursorのmcp.json',
			'gemini-cli': 'Gemini CLIのsettings.json',
			'github-copilot': 'VS CodeのMCPサーバー',
			'vs-code': 'MCP: Add Server',
			grok: 'カスタムコネクタまたはGrok Build CLI',
			'grok-bot': 'HTTP APIスキル',
			openclaw: 'openclaw mcp',
			hermes: 'OAuth対応のMCPサーバー',
			opencode: 'opencode.json',
			perplexity: 'リモートコネクタ',
			devin: 'MCP Marketplace',
			antigravity: 'ローカルブリッジ'
		}
	},
	cli: {
		title: 'MCPに対応していないエージェントを使う場合は？',
		text: 'シェルコマンドを実行できるエージェントなら、PostMovo CLIを使えます。どのコマンドもJSONで出力できるので、エージェントは推測せずに結果を読み取れます。ボットや自作のアプリからはAPIを利用できます。',
		cliDocs: 'CLIのドキュメント',
		apiDocs: 'APIのドキュメント',
		agents: 'すべてのAIエージェント'
	},
	orbit: {
		title: '1つのMCPリンクで、すべてのチャンネルへ',
		text: 'PostMovoでアカウントを一度接続すれば、どのMCPクライアントからでも投稿できます。公開は設定した時間にPostMovoが行います。'
	},
	security: {
		title: 'PostMovo MCPサーバーは安全ですか？',
		text: 'AIは、あなたが許可した権限の範囲で、あなたのPostMovoアカウントの中だけで動作します。',
		oauth: {
			title: 'OAuthでログイン、APIキーは不要',
			text: 'クライアントがブラウザでPostMovoのログイン画面を開きます。キーやパスワードをチャットに貼り付けることはありません。'
		},
		access: {
			title: '読み取り専用かフルアクセスか',
			text: '予定や結果の確認にはmcp:read、作成・予約・公開にはmcp:fullをクライアントが要求します。どちらかはログイン画面に表示されます。'
		},
		channels: {
			title: '接続済みのチャンネルだけ',
			text: 'AIが使えるのは、PostMovoのワークスペースに接続したチャンネルだけです。各SNSのルールにも従います。'
		},
		revoke: {
			title: 'いつでも取り消し可能',
			text: 'クライアントのアクセスは、PostMovoからいつでも取り消せます。下書きはカレンダーに残り、確認できます。'
		}
	},
	chats: {
		title: 'AIに何を頼めますか？',
		text: 'SNS担当のチームメンバーに頼むことなら何でも。会話の例を紹介します。',
		claude: {
			prompt: '接続済みのチャンネルを一覧にして、それぞれに新機能を紹介する投稿の下書きを作って。',
			reply:
				'YouTube、TikTok、Instagramが接続されています。チャンネルごとに1つずつ、下書きを3つ保存しました。ご確認ください。',
			done: 'PostMovoに下書きとして保存済み'
		},
		chatgpt: {
			prompt: '今週の動画3本を、1日1本ずつ午前10時にYouTubeへ予約して。',
			reply:
				'完了しました。月、火、水の午前10時にYouTubeへ予約しました。PostMovoで動画を承認してください。',
			done: 'PostMovoで予約済み'
		},
		cursor: {
			prompt: '先週の投稿で一番再生されたのはどれ？新しいコメントに返信しておいて。',
			reply:
				'一番再生されたのはリリース紹介の動画です。料金についての新しいコメント2件に返信しました。',
			done: 'PostMovoで返信済み'
		}
	},
	platforms: {
		title: 'AIはどのSNSに投稿できますか？',
		text: 'PostMovoが対応するすべてのSNS、全部で{count}です。',
		availableNow: '（利用可能）',
		open: '現在使えるのはそのうち{live}です。残りは、各SNSがPostMovoのアプリを承認しだい使えるようになります。',
		youtube:
			'YouTubeでは、動画もコメントへの返信も、PostMovoであなたが承認するまで公開されません。',
		approval: '承認の仕組み'
	},
	copy: {
		copy: 'コピー',
		copied: 'コピーしました',
		aria: '{label}をコピー'
	},
	faq: {
		title: 'よくある質問',
		items: [
			{
				question: 'MCPサーバーとは何ですか？',
				answer: [
					'Model Context Protocolは、AIアシスタントがアプリに接続するための標準的な方法です。MCPサーバーは、アプリの操作をアシスタントが呼び出せるツールとして提供します。PostMovoのサーバーは、チャンネル、投稿、メディア、コメント、数値を提供します。'
				]
			},
			{
				question: 'MCPリンクは秘密にする必要がありますか？',
				answer: [
					'いいえ。{mcpUrl}は全員共通です。アクセスできるかどうかはリンクではなく、PostMovoアカウントへのログインで決まります。'
				]
			},
			{
				question: 'アシスタントにはどのような権限が与えられますか？',
				answer: [
					'許可する前にログイン画面に表示されます。予定や結果を確認する読み取り専用（mcp:read）か、作成・予約・公開もできるフルアクセス（mcp:full）です。クライアントがどちらも指定しない場合はフルアクセスになるため、確認だけを任せたいときは設定でmcp:readを指定してください。接続を1つのワークスペースに限定することも、PostMovoからいつでも取り消すこともできます。'
				]
			},
			{
				question: 'アシスタントはYouTubeに投稿できますか？',
				answer: [
					'はい。ほかのSNSと同じように、タイトルと説明を書き、動画を追加して予約します。YouTubeのルールではアップロードごとにあなたの承認が必要なため、PostMovoが動画の承認をお願いし、そのあと予定の時間に公開します。',
					'コメントへの返信も同じで、PostMovoであなたが送信するまで待機します。'
				]
			},
			{
				question: 'OAuthクライアントIDを求められました。何を入力すればよいですか？',
				answer: [
					'どのような名前でもかまいません。たとえばChatGPTなら「ChatGPT」と入力し、シークレットは空欄にします。Claude、Cursor、VS Code、Gemini CLIは自動で登録されます。'
				]
			},
			{
				question: '料金はいくらですか？',
				answer: ['MCPサーバーに追加料金はなく、すべてのプランで使えます。{pricing}']
			}
		]
	},
	cta: {
		title: 'SNSの運用をAIに任せよう',
		text: 'PostMovo MCPリンクをアシスタントに追加すれば、頼むだけであらゆるSNSに投稿できます。',
		primary: '始める',
		secondary: '料金を見る'
	}
};

export default mcp;
