import type en from '../en/channels';

// Texts of the channels page (`index`) and of each channel's page (`page`). Words in braces are
// filled in by the page; keep them as they are: `{name}` (the channel's name), `{formats}` and
// `{formatsText}` (what it publishes, from `pages.formats`), `{names}` (channel names joined as
// "A、B、C"), `{open}` (the open channels joined as "A、B、またはC"), `{count}`, `{free}` and
// `{pricing}` (the price sentence from `pricing.line`). No sentence may depend on which channel
// `{name}` is. Product and assistant names stay in English.
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count}チャンネル',
		title: 'すべてのチャンネルを、1つのカレンダーで',
		lead: '{count}のSNSに投稿や動画を予約して、SNSごとのバージョンを用意し、成果を確認できます。一部のSNSは、お客様が接続できるようになる前に当社アプリの承認が必要です。承認され次第、順次利用できるようになります。',
		// The mark on each channel's card.
		availableNow: '利用可能',
		openingSoon: '近日対応',
		band: {
			title: '1つの投稿を、すべてのチャンネルへ',
			text: 'チャンネルを接続すれば、数分で最初の投稿を予約できます。{free}チャンネルまで無料です。'
		},
		faq: [
			{
				question: '現在、どのチャンネルを接続できますか？',
				answer: [
					'現在は{names}が利用できます。ほかのチャンネルも、各SNSが当社アプリを承認し次第、利用できるようになります。それぞれの状況は、各チャンネルのページで確認できます。'
				]
			},
			{
				question: 'なぜSNSによるPostMovoの承認が必要なのですか？',
				answer: [
					'多くのSNSは、ユーザーに代わって投稿するアプリを事前に審査しています。当社はそうしたチャンネルを審査の完了後に開放するので、接続したチャンネルは説明どおりに動作します。'
				]
			},
			{
				question: '同じ内容を複数のチャンネルに投稿できますか？',
				answer: [
					'はい。投稿を1つ書いてチャンネルを選び、予約する前に、チャンネルごとにテキスト、メディア、設定を変えられます。'
				]
			},
			{
				question: '1チャンネルあたりの料金はいくらですか？',
				answer: ['{pricing}']
			},
			{
				question: '使いたいSNSが見つからない場合は？',
				answer: ['アプリ内のチャンネル接続ダイアログからリクエストしてください。']
			}
		]
	},
	page: {
		title: '{name}予約投稿ツール：{formatsText}をまとめて予約',
		lead: '{name}の{formatsText}をまとめて予約し、下書きはAIエージェントに任せ、コメントはすべて1つのダッシュボードで管理。PostMovoはAIによる下書きと実際の分析データを組み合わせるので、つきっきりにならなくても、{name}チャンネルの更新が続きます。',
		leadPublish:
			'{name}の{formatsText}をまとめて予約し、下書きはAIエージェントに任せ、ほかのチャンネルと同じカレンダーで確認できます。つきっきりにならなくても、{name}チャンネルの更新が続きます。',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: '利用可能',
		opensWhenApproved: '{name}が当社アプリを承認し次第、利用可能',
		// Names the four cards under the headline for screen readers.
		cardsLabel: '{name}向けの機能',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: '{name}の投稿をまとめて予約',
				text: '1か月分の{formatsText}を、数分でキューに。{name}専用の投稿時間を決めておけば、リマインダーに頼ることも直前に慌てることもなく、PostMovoがチャンネルの更新を続けます。'
			},
			planner: {
				title: 'AIを活用した{name}コンテンツプランナー',
				text: 'Claude、ChatGPT、Codexに、1週間分の{name}の投稿を頼めます。あなたらしい文体でキャプションを書き、下書きとしてカレンダーに入れてくれるので、あとは確認するだけです。'
			},
			inbox: {
				title: '{name}のコメントすべてに、1つの受信トレイで返信',
				text: 'タブを行き来する必要はもうありません。{name}のコメントはPostMovoの中で読んで返信でき、定型返信や、対応が必要なコメントだけを表示するフィルターも使えます。'
			},
			everyNetwork: {
				title: '{name}にも、ほかのすべてのSNSにも投稿',
				text: '一度書くだけで、{name}とほかのチャンネルに、同じ投稿のそれぞれのバージョンを用意できます。テキスト、メディア、設定はチャンネルごとに変えられます。'
			},
			analytics: {
				title: '本当に役立つ{name}分析',
				text: '表示回数とエンゲージメントを伸ばしている{name}の投稿を見つけ、公平に比較して、うまくいっている内容の投稿をさらに予約できます。'
			},
			teams: {
				title: 'チームのための設計',
				text: 'チームメンバーを招待して、{name}の投稿を誰が書き、誰が承認するかを決められます。'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: '{name}の投稿の計画も予約も、エンゲージメントの向上も、1つのアプリで',
			text: '{name}の予約投稿ツールに必要なのは、時間どおりに投稿することだけではありません。PostMovoはAIエージェント、共有のコンテンツカレンダー、コメントの受信トレイ、実際の数字を1つにまとめるので、{name}マーケティングの作業全体が、5つの画面ではなく1つの画面で完結します。',
			textPublish:
				'{name}の予約投稿ツールに必要なのは、時間どおりに投稿することだけではありません。PostMovoはAIエージェント、共有のコンテンツカレンダー、チームでの承認を1つにまとめるので、{name}の作業全体が、5つの画面ではなく1つの画面で完結します。',
			allInOne: {
				title: 'オールインワンの{name}マーケティングツール',
				text: '{formatsText}を週・月のカレンダーで予約し、AIでキャプションを下書きし、チームで承認。すべてが、着実に発信を続けるチームのために作られた1つの画面でできます。'
			},
			ai: {
				title: 'AIで{name}のコンテンツ作成を加速',
				text: '空っぽの入力欄を前に悩むことはもうありません。Claude、ChatGPT、CodexをMCPで接続すると、あなたのトーンで{name}のキャプションを書いて、コンテンツカレンダーに入れてくれます。あとは予約するか、確認するだけです。'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: '{name}のコンテンツをすべてのSNSに同時投稿',
				text: '投稿を1つ書けば、{names}にワンクリックで公開できます。キャプション、メディア、設定は、SNSごとに別々に用意できます。'
			},
			approvals: {
				title: 'スプレッドシートいらずのチーム承認',
				text: '編集者、レビュー担当者、クライアントを招待。{name}の投稿を誰が書き、誰が承認するかを決めれば、チャットで承認を催促して回る必要はなくなります。'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: '{name}で効果のある投稿がわかる',
				text: '投稿ごとの表示回数とエンゲージメントを確認し、並べ替えて成果の出た投稿を見つけ、似た内容をさらに予約できます。'
			},
			inbox: {
				title: 'すべてを1つの受信トレイに',
				text: '{name}を、フォロワーから反応が届くほかのチャンネルと並べて管理し、コメントには1つの受信トレイから返信できます。'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt: '春の新メニューについて、来週の{name}の投稿を計画して、次の空き枠に予約して。',
			reply: '{name}の投稿を5本下書きして、月曜から金曜のキューに追加しました。',
			firstPost: '春が来ました。新メニューも登場です🌸',
			secondPost: '舞台裏：初めての日の出撮影'
		},
		youtube: {
			ai: 'Claude、ChatGPT、CodexをMCPで接続すると、あなたのトーンでYouTubeのタイトルと説明文を書いて、下書きとして保存してくれます。アップロードは、毎回あなたがPostMovoで承認します。',
			prompt: '春の新メニューについて、来週のYouTube動画を計画して、下書きに保存して。',
			reply:
				'YouTubeの下書きを、月曜から金曜の分まで5本保存しました。PostMovoで開いて、1本ずつ承認してください。',
			bulk: 'YouTubeのキューに好きなだけ投稿を追加するか、下書きをカレンダーにドラッグします。AIエージェントに1週間分の下書きを準備させて、あなたが1本ずつ承認することもできます。',
			assistant:
				'アシスタントができるのは、下書きの準備までです。PostMovoのMCPサーバーに接続してYouTubeの下書きを頼み、できた下書きをPostMovoで開いて、あなたが予約または公開します。YouTubeのコメント、数字、チャンネル情報は、アシスタントには見えません。',
			api: 'はい、下書き用のAPIがあります。REST API、SDK、CLIで、動画、タイトル、説明文の入ったYouTubeの下書きを作成できます。アップロードは毎回あなたがPostMovoで承認し、公開されたときはWebhookで通知を受け取れます。'
		},
		limits: {
			title: '{name}の文字数とメディアの上限',
			text: '{name}の1投稿に入れられる量です。予約の前に、PostMovoがすべての投稿をこの上限と照らし合わせます。',
			rows: {
				text: '文字数',
				images: '1投稿の画像数',
				video: '動画',
				comments: 'PostMovoでのコメント対応',
				insights: 'インサイトの数値',
				deletes: '公開済み投稿の削除'
			},
			yes: '対応',
			no: '非対応',
			all: 'メディアの上限一覧'
		},
		networks: {
			facebook: {
				connect: 'Facebookでログインし、管理しているページを選びます。',
				rule: '1つの投稿に複数の写真か動画1本を入れられます。ストーリーズは写真1枚か動画1本です。'
			},
			instagram: {
				connect:
					'ビジネスアカウントかクリエイターアカウントが必要です。Instagramでログインするか、ページとリンク済みならFacebook経由でログインします。',
				rule: 'カルーセルには写真と動画を混ぜられます。ストーリーズはキャプションなしで公開されます。'
			},
			threads: {
				connect: 'Threadsアカウントでログインします。',
				rule: '絵文字は1つで2文字以上に数えられます。長い文章はスレッドとして投稿できます。'
			},
			linkedin: {
				connect: 'LinkedInでログインし、自分のプロフィールか、管理しているページに投稿します。',
				rule: '画像と動画のほか、PDF、Word、PowerPointの文書も添付できます。スレッドの2つ目以降の投稿はコメントとして表示されます。'
			},
			bluesky: {
				connect:
					'ハンドルとアプリパスワードを入力します。パスワードはBlueskyのSettings › Privacy and security › App passwordsで作成します。',
				rule: '1つの投稿に入れられるのは、画像か動画1本のどちらかです。GIFアニメーションは動画として投稿されます。'
			},
			x: {
				connect: 'Xでログインします。Xへの投稿にはPostMovoの有料プランが必要です。',
				rule: 'リンクは長さに関係なく、同じ文字数として数えられます。X Premiumのアカウントなら、ずっと長い投稿を書けます。'
			},
			tiktok: {
				connect: 'TikTokの個人アカウントかビジネスアカウントでログインします。',
				rule: '投稿は動画1本か写真のセットです。テキストだけの投稿はできません。'
			},
			youtube: {
				connect: 'Googleでログインし、チャンネルを選びます。',
				rule: '1回のアップロードは、タイトル付きの動画1本です。短い縦長または正方形の動画はショートとして公開されます。'
			},
			googlebusiness: {
				connect: 'プロフィールを管理しているGoogleアカウントでログインし、店舗を選びます。',
				rule: '最新情報のほか、特典やイベントも投稿できます。Googleが1件ずつ審査してから表示されます。'
			},
			pinterest: {
				connect: 'Pinterestのビジネスアカウントを接続します。',
				rule: 'ピンはどれも自分のボードに保存されます。動画ピンにはカバー画像が必要です。'
			},
			mastodon: {
				connect: 'サーバーのアドレスを入力し、そのサーバーでログインします。',
				rule: 'リンクは長さに関係なく、同じ文字数として数えられます。サーバーが独自の上限を設けている場合もあります。'
			},
			discord: {
				connect:
					'管理しているサーバーにPostMovoのボットを追加するか、Webhookのアドレスを貼り付けます。',
				rule: 'PostMovoはここではメッセージの送信だけを行います。返信はDiscordに残ります。'
			},
			telegram: {
				connect:
					'PostMovoのボットを、投稿できる管理者としてチャンネルかグループに追加し、そこでコマンドを1つ送信します。',
				rule: '画像や動画に付ける文章は上限が短めです。入りきらない分は2通目のメッセージとして続きます。'
			},
			slack: {
				connect: 'SlackのワークスペースでPostMovoを許可し、投稿先のチャンネルを選びます。',
				rule: 'プライベートチャンネルには、先にPostMovoを招待してください。PostMovoは投稿を送信するだけで、会話は読みません。'
			},
			tumblr: {
				connect: 'Tumblrでログインします。別のブログを選ばなければ、メインのブログに投稿されます。',
				rule: '1つの投稿に入れられるのは、画像か動画1本です。'
			},
			wordpress: {
				connect:
					'サイトのアドレス、ユーザー名、Users › Profileで作ったアプリケーションパスワードを入力します。',
				rule: '投稿にはタイトルが必要です。Markdownは見出し、リスト、リンクに変換されます。'
			},
			devto: {
				connect: 'DEVのSettings › ExtensionsにあるAPIキーを貼り付けます。',
				rule: '記事にはタイトルが必要で、タグも付けられます。カバーは画像へのリンクで指定します。'
			},
			hashnode: {
				connect: 'アクセストークンを貼り付けます。ブログにはHashnode Proが必要です。',
				rule: '記事にはタイトルが必要で、選んだブログに公開されます。'
			},
			nostr: {
				connect: '秘密鍵を入力します。PostMovoは暗号化して保管します。',
				rule: 'リレーが独自に短い上限を設けている場合があります。'
			},
			twitch: {
				connect: 'Twitchでログインします。PostMovoは自分のチャンネルのチャットに書き込みます。',
				rule: 'メッセージは1行のテキストで、画像は付けられません。'
			},
			kick: {
				connect: 'Kickでログインします。PostMovoは自分のチャンネルのチャットに書き込みます。',
				rule: 'メッセージは1行のテキストで、画像は付けられません。'
			},
			dribbble: {
				connect: 'Dribbbleでログインします。ショットをアップロードできるアカウントが必要です。',
				rule: 'ショットはタイトル付きの4:3の画像1枚で、タグも付けられます。'
			},
			whop: {
				connect: 'Whopの開発者ダッシュボードにあるAPIキーを貼り付けます。',
				rule: '投稿はどれも、選んだフォーラムに送られます。'
			},
			listmonk: {
				connect: 'サーバーのアドレスと、Admin › Usersで作ったAPIユーザーを入力します。',
				rule: 'キャンペーンには件名とリストが必要です。'
			},
			pixelfed: {
				connect: 'サーバーのアドレスを入力し、そのサーバーでログインします。',
				rule: '投稿は写真1枚かアルバムです。サーバーが独自の上限を設けている場合もあります。'
			},
			peertube: {
				connect:
					'サーバーのアドレス、ユーザー名、パスワードを入力します。PostMovoはパスワードを保管しません。',
				rule: '動画にはタイトルとチャンネルが必要です。サーバーでの処理が終わると表示されます。'
			},
			lemmy: {
				connect: 'サーバーのアドレス、ユーザー名、パスワードを入力します。',
				rule: '投稿にはタイトルとコミュニティが必要で、そのコミュニティのルールに従います。内容はテキスト、リンク、画像1枚のいずれかです。'
			},
			piefed: {
				connect: 'サーバーのアドレス、ユーザー名、パスワードを入力します。',
				rule: '投稿にはタイトルとコミュニティが必要で、そのコミュニティのルールに従います。内容はテキスト、リンク、画像1枚のいずれかです。'
			}
		},
		band: {
			title: '{name}の運用をもっとラクに',
			text: '1か月分の{name}の投稿を前もって下書きし、ちょうどよい時間に公開されるよう予約。空いた時間は、好きなことに使えます。'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'PostMovoで{name}への自動投稿を設定するには？',
				answer:
					'「チャンネル」で{name}アカウントを接続し、投稿時間を設定してから、{name}のキューに投稿を追加します。投稿はそれぞれ次の空き時間に入り、PostMovoがその時間に公開します。'
			},
			bulk: {
				question: '{name}の投稿を複数まとめて予約するには？',
				answer:
					'{name}のキューに好きなだけ投稿を追加するか、下書きをカレンダーにドラッグします。AIエージェントに、1週間分の計画と予約を1回の依頼で任せることもできます。'
			},
			formats: {
				question: '{name}には何を公開できますか？',
				answer:
					'{formats}です。投稿作成画面には{name}が対応している設定が表示され、予約する前に文字数とメディアの制限がチェックされます。'
			},
			available: {
				question: '{name}は今すぐ使えますか？',
				answerOpen: 'はい。{name}は今すぐ接続できます。',
				answerDraft:
					'はい。{name}は今すぐ接続できます。{name}が直接投稿を審査している間、投稿は下書きとして{name}の受信箱に届き、アプリから公開します。',
				answerLater:
					'{name}は、{name}が当社アプリを承認し次第、お客様に開放されます。まずは{open}で無料で始めて、開放されたら{name}を接続してください。'
			},
			free: {
				question: '無料で使える{name}予約投稿ツールはありますか？',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name}は有料プランで使えます。料金は1チャンネルあたり月額{price}から、年払いなら{yearly}からです。無料プランでは、ほかのチャンネルを{free}つまで接続できます。'
			},
			analytics: {
				question: 'PostMovoでは{name}のどんな分析データを見られますか？',
				answer:
					'{name}チャンネル全体と投稿ごとの、表示回数、エンゲージメント、フォロワー数の増減です。レポートとして書き出すこともできます。'
			},
			assistant: {
				question: 'ClaudeなどのAIアシスタントから{name}の投稿を予約できますか？',
				answer:
					'はい。アシスタントをPostMovoのMCPサーバーに接続して、{name}の投稿の下書きや予約を頼んでください。すべてカレンダーに表示されるので、先に確認できます。'
			},
			api: {
				question: 'PostMovoに{name}の予約投稿用の公開APIはありますか？',
				answer:
					'はい。REST API、SDK、CLIで、アプリと同じように{name}の投稿を作成・予約できます。公開されたときはWebhookで通知を受け取れます。'
			}
		}
	}
};

export default channels;
