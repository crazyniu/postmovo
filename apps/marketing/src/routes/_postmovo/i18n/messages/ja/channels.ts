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
				answer: '{pricing}'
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
