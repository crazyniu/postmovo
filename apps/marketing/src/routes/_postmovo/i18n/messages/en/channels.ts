// What the channels page (`/channels`, under `index`) and each channel's page
// (`/channels/<slug>`, under `page`) say. Claim only what PostMovo does today.
//
// One set of sentences serves every channel page, so the channel is a placeholder in all of
// them but `page.networks`, which holds each network's own facts.
// Words in braces are filled in by the page; keep them as they are in every language:
//   {name}         the channel's name, never translated (YouTube, X, Google Business)
//   {formats}      what the channel publishes, as written in `pages.formats.*.title`
//   {formatsText}  the same, as written in `pages.formats.*.text`
//   {names}        a list of channel names joined the way the language joins a list ("A, B and C")
//   {open}         the channels open today, joined with "or" ("A, B or C")
//   {count}        how many networks PostMovo publishes to
//   {free}         how many channels are free
//   {pricing}      the price sentence from `pricing.line`
// Product and assistant names (PostMovo, Claude, ChatGPT, Codex, MCP, REST API, SDK, CLI) stay
// as they are. The "Start for $0" buttons and "Channels" label come from `shell`.
const channels = {
	index: {
		// Small capitals above the headline.
		tag: '{count} CHANNELS',
		title: 'Every channel, one calendar',
		lead: 'Schedule posts and videos to {count} networks, give each one its own version, and see what worked. Some networks approve our app before customers can connect them; we open those as approvals arrive.',
		// The mark on each channel's card.
		availableNow: 'Available now',
		openingSoon: 'Opening soon',
		band: {
			title: 'One post, every channel',
			text: 'Connect your channels and schedule your first post in minutes. It is free for up to {free} channels.'
		},
		faq: [
			{
				question: 'Which channels can I connect today?',
				answer: [
					'{names} are open now. The others open as each network approves our app; their pages show where they stand.'
				]
			},
			{
				question: 'Why does a network have to approve PostMovo?',
				answer: [
					'Many networks review an app before it can publish on behalf of their users. We only open such a channel once that review is done, so what you connect works the way we describe it.'
				]
			},
			{
				question: 'Can I post the same content to several channels?',
				answer: [
					'Yes. Write one post, pick the channels, and give each one its own text, media and settings before you schedule.'
				]
			},
			{
				question: 'How much does each channel cost?',
				answer: ['{pricing}']
			},
			{
				question: 'Is a network missing?',
				answer: ['Request it from the Connect dialog in the app.']
			}
		]
	},
	page: {
		title: '{name} scheduler for {formatsText}',
		lead: 'Schedule {name} {formatsText} in bulk, let your AI agent draft them, and answer the comments in one inbox. The numbers from {name} show you what to post next.',
		// The lead for a channel whose comments or numbers PostMovo does not show.
		leadPublish:
			'Schedule {name} {formatsText} in bulk, let your AI agent draft them, and see them on one calendar with your other channels. PostMovo publishes each one to {name} at the time you set.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: 'Available now',
		opensWhenApproved: 'Opens when {name} approves our app',
		// Names the four cards under the headline for screen readers.
		cardsLabel: '{name} features',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: 'Schedule {name} posts in bulk',
				text: 'Queue a month of {formatsText} in one sitting. {name} gets its own posting times, and PostMovo publishes each post when its time comes.'
			},
			planner: {
				title: 'AI-powered {name} content planner',
				text: 'Ask Claude, ChatGPT or Codex for a week of {name} posts. They write captions in your voice and drop them onto your calendar as drafts, ready to review.'
			},
			inbox: {
				title: 'Reply to every {name} comment in one inbox',
				text: 'Stop hopping between tabs. Read and answer {name} comments inside PostMovo, with saved replies and a filter for the ones that need you.'
			},
			everyNetwork: {
				title: 'Post to {name} and every other network',
				text: 'Write once and give {name} and your other channels their own version of the same post, each with its own text, media and settings.'
			},
			analytics: {
				title: '{name} analytics for every post',
				text: 'See which {name} posts drive views and engagement, compare them fairly and schedule more of what already works.'
			},
			teams: {
				title: 'Built for teams',
				text: 'Invite teammates and decide who writes {name} posts and who approves them.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: 'Plan, schedule and improve your {name} posts in one app',
			text: 'A {name} post scheduler should do more than post on time. PostMovo pairs your AI agent, a shared content calendar, a comment inbox and real numbers, so your whole {name} marketing workflow lives in one window instead of five.',
			// The same for a channel whose comments or numbers PostMovo does not show.
			textPublish:
				'A {name} post scheduler should do more than post on time. PostMovo pairs your AI agent, a shared content calendar and team approvals, so your whole {name} workflow lives in one window instead of five.',
			allInOne: {
				title: 'The all-in-one {name} marketing tool',
				text: 'Schedule {formatsText} on a week or month calendar, draft captions with AI and approve with teammates, all in one place.'
			},
			ai: {
				title: 'Write {name} posts with your AI assistant',
				text: 'Connect Claude, ChatGPT or Codex over MCP and they write {name} captions in your tone and load them into your content calendar, ready to schedule or review.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: 'Cross-post {name} content to every network',
				text: 'Write one post and publish it to {names} with a single click. Each network gets its own caption, media and settings.'
			},
			approvals: {
				title: 'Team approvals without the spreadsheet',
				text: 'Invite editors, reviewers and clients. Decide who writes {name} posts and who approves them, and stop chasing sign-off in chat threads.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: 'Know what works on {name}',
				text: 'See views and engagement per post, sort for the ones that worked, and schedule more of them.'
			},
			inbox: {
				title: 'Everything in one inbox',
				text: 'Keep {name} next to the channels where your audience talks back, and answer comments from one inbox.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt:
				"Plan next week's {name} posts about our spring menu and put them in my next open slots.",
			reply: 'I drafted five {name} posts and added them to your queue for Monday to Friday.',
			firstPost: 'Spring is here and so is our new menu 🌸',
			secondPost: 'Behind the scenes: our first sunrise shoot'
		},
		// YouTube's rules ask the person to approve every upload: an assistant and the API stop at
		// drafts, and see no YouTube data. On its page these replace `rows.ai.text`, the sample chat
		// and three answers. Change them together with `home.youtube` and the privacy policy.
		youtube: {
			ai: 'Connect Claude, ChatGPT or Codex over MCP and they write YouTube titles and descriptions in your tone and save them as drafts. You approve every upload in PostMovo.',
			prompt: "Plan next week's YouTube videos about our spring menu and save them as drafts.",
			reply:
				'I saved five YouTube drafts for Monday to Friday. Open them in PostMovo to approve each one.',
			bulk: 'Add as many posts as you like to the YouTube queue, or drag drafts onto the calendar. Your AI agent can prepare a whole week of drafts, and you approve each one.',
			assistant:
				'Your assistant can prepare them. Connect it to the PostMovo MCP server and ask for YouTube drafts, then open each draft in PostMovo and schedule or publish it yourself. The assistant can’t see your YouTube comments, numbers or channel details.',
			api: 'Yes, for drafts. The REST API, SDK and CLI create YouTube drafts with video, title and description. You approve every upload in PostMovo, and webhooks tell you when the video is published.'
		},
		// What one post may carry; the numbers come from `channel-limits.ts`.
		limits: {
			title: '{name} character and media limits',
			text: 'What one {name} post can carry. PostMovo checks every post against these limits before you schedule it.',
			rows: {
				text: 'Characters',
				images: 'Images per post',
				video: 'Video',
				comments: 'Comments in PostMovo',
				insights: 'Numbers in Insights',
				deletes: 'Delete a sent post'
			},
			yes: 'Yes',
			no: 'No',
			all: 'All media limits'
		},
		// What differs from network to network: how an account is connected (after the first
		// question's answer) and what to know about a post there (under the limits). Numbers stay
		// out; they come from `channel-limits.ts`.
		networks: {
			facebook: {
				connect: 'Sign in with Facebook and choose a Page you manage.',
				rule: 'A post holds several photos or one video. A Story takes a single photo or video.'
			},
			instagram: {
				connect:
					'You need a Business or Creator account. Sign in with Instagram, or through Facebook if the account is linked to a Page.',
				rule: 'A carousel can mix photos and videos. A Story goes out without a caption.'
			},
			threads: {
				connect: 'Sign in with your Threads account.',
				rule: 'An emoji counts as more than one character, and a longer text can go out as a thread.'
			},
			linkedin: {
				connect: 'Sign in with LinkedIn and post to your profile or to a Page you manage.',
				rule: 'Besides pictures and video, a post can carry a PDF, Word or PowerPoint document. The further posts of a thread appear as comments.'
			},
			bluesky: {
				connect:
					'Enter your handle and an app password, which you create in Bluesky under Settings › Privacy and security › App passwords.',
				rule: 'A post holds either images or one video. An animated GIF is posted as a video.'
			},
			x: {
				connect: 'Sign in with X. Publishing to X needs a paid PostMovo plan.',
				rule: 'Every link counts the same, however long it is. X Premium accounts can write much longer posts.'
			},
			tiktok: {
				connect: 'Sign in with a personal or business TikTok account.',
				rule: 'A post is one video or a set of photos, never text alone.'
			},
			youtube: {
				connect: 'Sign in with Google and choose the channel.',
				rule: 'Every upload is one video with a title. Short upright or square videos go out as Shorts.'
			},
			googlebusiness: {
				connect:
					'Sign in with the Google account that manages the profile and choose the location.',
				rule: 'An update can also be an offer or an event. Google reviews each one before it appears.'
			},
			pinterest: {
				connect: 'Connect a Pinterest business account.',
				rule: 'Every Pin goes to one of your boards, and a video Pin needs a cover picture.'
			},
			mastodon: {
				connect: 'Enter the address of your server and sign in there.',
				rule: 'Every link counts the same, however long it is. Your server can set limits of its own.'
			},
			discord: {
				connect: 'Add the PostMovo bot to a server you manage, or paste a webhook address.',
				rule: 'PostMovo only sends messages here; replies stay in Discord.'
			},
			telegram: {
				connect:
					'Add the PostMovo bot to your channel or group as an admin who may post, then send one command there.',
				rule: 'The text under a picture or video has a shorter limit. What does not fit follows as a second message.'
			},
			slack: {
				connect: 'Approve PostMovo in your Slack workspace, then choose the channels it posts to.',
				rule: 'Invite PostMovo to a private channel first. It sends your posts and does not read your conversations.'
			},
			tumblr: {
				connect: 'Sign in with Tumblr. Posts go to your main blog unless you pick another one.',
				rule: 'A post takes pictures or one video.'
			},
			wordpress: {
				connect:
					'Enter the address of your site, your user name and an application password from Users › Profile.',
				rule: 'A post needs a title. Markdown becomes headings, lists and links.'
			},
			devto: {
				connect: 'Paste an API key from Settings › Extensions on DEV.',
				rule: 'An article needs a title and can have tags. Its cover is a link to a picture.'
			},
			hashnode: {
				connect: 'Paste your access token. The blog needs Hashnode Pro.',
				rule: 'An article needs a title and goes to the blog you choose.'
			},
			nostr: {
				connect: 'Enter your private key. PostMovo keeps it encrypted.',
				rule: 'A relay can set a shorter limit of its own.'
			},
			twitch: {
				connect: 'Sign in with Twitch. PostMovo writes in the chat of your own channel.',
				rule: 'A message is one line of text, without pictures.'
			},
			kick: {
				connect: 'Sign in with Kick. PostMovo writes in the chat of your own channel.',
				rule: 'A message is one line of text, without pictures.'
			},
			dribbble: {
				connect: 'Sign in with Dribbble. Your account must be allowed to upload shots.',
				rule: 'A shot is one picture in 4:3 with a title, and can have tags.'
			},
			whop: {
				connect: 'Paste an API key from the Whop developer dashboard.',
				rule: 'Every post goes to a forum you choose.'
			},
			listmonk: {
				connect: 'Enter the address of your server and an API user from Admin › Users.',
				rule: 'A campaign needs a subject and a list.'
			},
			pixelfed: {
				connect: 'Enter the address of your server and sign in there.',
				rule: 'A post is one photo or an album. Your server can set limits of its own.'
			},
			peertube: {
				connect:
					'Enter the address of your server, your user name and your password. PostMovo does not keep the password.',
				rule: 'A video needs a title and a channel. It appears once your server has processed it.'
			},
			lemmy: {
				connect: 'Enter the address of your server, your user name and your password.',
				rule: 'Every post needs a title and a community, whose rules apply. It holds text, a link or one image.'
			},
			piefed: {
				connect: 'Enter the address of your server, your user name and your password.',
				rule: 'Every post needs a title and a community, whose rules apply. It holds text, a link or one image.'
			}
		},
		band: {
			title: 'Take the hassle out of {name}',
			text: 'Draft a month of {name} posts in advance and schedule them to go live at the right time, leaving you more time for the things you love.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'How do I set up automatic posts on {name} with PostMovo?',
				answer:
					'Connect your {name} account under Channels, set its posting slots, then add posts to the {name} queue. Each one takes the next open slot and PostMovo publishes it at that time.'
			},
			bulk: {
				question: 'How do I schedule multiple {name} posts at once?',
				answer:
					'Add as many posts as you like to the {name} queue, or drag drafts onto the calendar. You can also ask your AI agent to plan and schedule a whole week in one request.'
			},
			formats: {
				question: 'What can I publish to {name}?',
				answer:
					'{formats}. The composer shows the settings {name} supports and checks length and media limits before you schedule.'
			},
			available: {
				question: 'Is {name} available today?',
				answerOpen: 'Yes. You can connect {name} today.',
				answerDraft:
					'Yes. You can connect {name} today. While {name} reviews direct posting, your posts arrive in your {name} inbox as drafts, and you publish them in the app.',
				answerLater:
					'{name} opens to customers once {name} approves our app. Start free now with {open}, and connect {name} when it opens.'
			},
			free: {
				question: 'Is there a free {name} scheduler?',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} is part of the paid plans, which start at {price} per channel a month, or {yearly} with yearly billing. The Free plan covers {free} other channels.'
			},
			analytics: {
				question: 'What {name} analytics does PostMovo show?',
				answer:
					'Views, engagement and follower changes for your {name} channel and for each post, with a report you can export.'
			},
			assistant: {
				question: 'Can I schedule {name} posts from Claude or another AI assistant?',
				answer:
					'Yes. Connect your assistant to the PostMovo MCP server and ask it to draft or schedule {name} posts. Everything appears on your calendar, where you can review it first.'
			},
			api: {
				question: 'Does PostMovo have a public API for {name} scheduling?',
				answer:
					'Yes. The REST API, SDK and CLI create and schedule {name} posts the same way the app does, and webhooks tell you when they publish.'
			}
		}
	}
};

export type ChannelsMessages = typeof channels;
export default channels;
