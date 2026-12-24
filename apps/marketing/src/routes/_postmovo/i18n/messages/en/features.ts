// What the feature pages at `/features/<slug>` say. Claim only what PostMovo does today.
//
// `page` holds the words every feature page shares; each other entry is one feature's page:
// its headline, the sections with their side card (`aside`) and its questions. The feature's
// name and menu line come from `shell.nav.features`, its title and description from `pages`.
//
// Words in braces are filled in by the page: `{free}` (how many channels are free), `{price}` (a
// price with its currency sign, so never type a number or a sign next to it) and `{name}` (the
// feature's name). Keep them as they are in every language. Names of app pages and tabs (Publish,
// Community, Insights, Home, Review, Queue, Drafts, Sent), of roles (Admin, Editor, Approver,
// Viewer) and of plans (Free, Team) should read the way the same words do on the pricing page
// and in the menus. Channel and product names stay as they are.
const features = {
	page: {
		cta: 'Get started for free',
		pricing: 'See pricing',
		note: 'Free for up to {free} channels, then {price} per channel a month',
		sectionsLabel: 'What {name} does',
		worksTitle: '{name} works with these channels',
		worksText:
			'Some networks are open today. The others open as each network approves the PostMovo app.',
		availableNow: 'Available now',
		openingNext: 'Opening next',
		moreTitle: 'More in PostMovo',
		moreText: 'One workspace for ideas, publishing, comments, numbers and your team.',
		// The page at `/features`: every feature with a link to its own page.
		hub: {
			title: 'One social media management tool, start to finish',
			lead: 'Collect ideas, schedule posts, answer comments and read the numbers in one workspace: on your own, with your team or through an AI agent.',
			more: 'More about {name}'
		}
	},
	publish: {
		headline: 'A social media calendar you can drag',
		lead: 'Plan the week on one calendar, give each channel its own queue and posting times, and let PostMovo publish every post on schedule.',
		sections: [
			{
				title: 'See the whole week before it goes out',
				body: 'The calendar has day, week and month views. In the day and week views, drag a scheduled post to a new time and it snaps to 15-minute steps. The new time is saved when you let go, and you can undo it.',
				points: [
					'Day, week and month views',
					'Drag a post to move it',
					'Times snap to 15-minute steps'
				],
				aside: {
					label: 'Move a post',
					rows: [
						{
							text: 'Open the week view'
						},
						{
							text: 'Drag the post to a new time'
						},
						{
							text: 'Let go, and the time is saved'
						}
					]
				}
			},
			{
				title: 'A queue for every channel',
				body: "Set posting times and a time zone for each channel. Add a post to the queue and it takes that channel's next open time. Pause a queue and its scheduled posts wait until you resume.",
				points: [
					'Posting times for each channel',
					'A time zone for each channel',
					'Pause and resume a queue'
				],
				aside: {
					label: 'How a queue works',
					rows: [
						{
							text: 'Set the posting times for a channel'
						},
						{
							text: 'Add a post to its queue'
						},
						{
							text: 'The post takes the next open time'
						}
					]
				}
			},
			{
				title: 'One post, a version for each channel',
				body: 'Write a post once, then adjust the text, media and settings for each channel. The composer checks length and media limits for every network before you schedule.',
				points: [
					'Text and media for each channel',
					'Length and media checks before you schedule',
					'First comment scheduling'
				],
				aside: {
					label: 'One idea, three versions',
					rows: [
						{
							text: 'YouTube',
							note: 'A Short with a title and description'
						},
						{
							text: 'Discord',
							note: 'A channel announcement'
						},
						{
							text: 'Telegram',
							note: 'A channel post'
						}
					]
				}
			},
			{
				title: 'Know where every post stands',
				body: 'The Publish page has a tab for each stage, so you always know what is scheduled, what is still being written, what waits for approval and what has gone out. You can also delete a sent post from YouTube, Bluesky, Mastodon, WordPress and other networks that allow it, without leaving PostMovo.',
				points: [
					'Queue, Drafts, Approvals and Sent tabs',
					'A list view and a calendar view',
					'Delete a sent post from its network'
				],
				aside: {
					label: 'Publish tabs',
					rows: [
						{
							text: 'Queue',
							note: 'Scheduled to go out'
						},
						{
							text: 'Drafts',
							note: 'Still being written'
						},
						{
							text: 'Approvals',
							note: 'Waiting for an approver'
						},
						{
							text: 'Sent',
							note: 'Published'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Is there a fee for each post?',
				answer: [
					'No. PostMovo is priced per connected channel, never per post. The Free plan covers up to three channels.'
				]
			},
			{
				question: 'Can each channel post on its own schedule?',
				answer: [
					'Yes. Every channel has its own queue with its own posting times and time zone. A post added to a queue takes that channel’s next open time.'
				]
			},
			{
				question: 'Can I move a post after I schedule it?',
				answer: [
					'Yes. Drag it to a new time in the day or week view of the calendar. It snaps to 15-minute steps and the new time is saved when you let go.'
				]
			},
			{
				question: 'Can an AI agent schedule posts for me?',
				answer: [
					'Yes. Connect Claude, ChatGPT, Cursor or another MCP client to the PostMovo MCP server. What it schedules appears on your calendar, where you can review it.',
					'For YouTube it prepares drafts, and you approve every upload in PostMovo.'
				]
			}
		]
	},
	create: {
		headline: 'An ideas board for your social media posts',
		lead: 'Save ideas the moment you have them, tag them, and turn the best ones into posts when you are ready.',
		sections: [
			{
				title: 'Keep every idea in one place',
				body: 'Put ideas on one board instead of in notes, chats and screenshots. An idea can be a rough line. You decide later whether it becomes a post.',
				points: [
					'One board for every idea',
					'Rough notes are fine',
					'An idea stays an idea until you turn it into a post'
				],
				aside: {
					label: 'On the board',
					rows: [
						{
							text: 'A question a customer asked',
							note: 'Idea'
						},
						{
							text: 'Behind the scenes of the new release',
							note: 'Idea'
						},
						{
							text: 'Three mistakes we made this year',
							note: 'Idea'
						}
					]
				}
			},
			{
				title: 'Tags that keep the board readable',
				body: 'Tag ideas by theme, campaign or format, so related ideas sit together when you plan the week.',
				points: [
					'Tags for themes and campaigns',
					'Group ideas by format',
					'Find related ideas faster'
				],
				aside: {
					label: 'Example tags',
					rows: [
						{
							text: 'Launch',
							note: 'Campaign'
						},
						{
							text: 'How-to',
							note: 'Theme'
						},
						{
							text: 'Short video',
							note: 'Format'
						}
					]
				}
			},
			{
				title: 'Templates for posts you repeat',
				body: 'Save the shape of a post you write often, such as a weekly update or a launch note, as a template. Start from it next time and change only what is new.',
				points: [
					'Reusable post templates',
					'Start from a template, then edit',
					'Less typing for recurring posts'
				],
				aside: {
					label: 'Good templates',
					rows: [
						{
							text: 'Weekly update',
							note: 'Every Friday'
						},
						{
							text: 'New video announcement',
							note: 'Every upload'
						},
						{
							text: 'Release note',
							note: 'Every launch'
						}
					]
				}
			},
			{
				title: 'From idea to scheduled post',
				body: 'When an idea is ready, turn it into a post. Give each channel its own version, then pick a time or add it to a queue.',
				points: [
					'Turn an idea into a post',
					'A version for each channel',
					'Schedule it or add it to a queue'
				],
				aside: {
					label: 'From idea to post',
					rows: [
						{
							text: 'Pick an idea from the board'
						},
						{
							text: 'Turn it into a post and adjust each version'
						},
						{
							text: 'Schedule it or add it to a queue'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'What is the ideas board for?',
				answer: [
					'It holds post ideas until you are ready to write them. You can tag ideas and turn any of them into a post.'
				]
			},
			{
				question: 'Does an idea publish by itself?',
				answer: ['No. An idea stays on the board until you turn it into a post and schedule it.']
			},
			{
				question: 'Are tags and templates included?',
				answer: ['Yes. Both are part of every plan, the Free plan included.']
			},
			{
				question: 'Can I use the ideas board for free?',
				answer: ['Yes. The Free plan keeps up to 100 ideas. Paid plans have no limit.']
			}
		]
	},
	community: {
		headline: 'One social media inbox for your comments',
		lead: 'Read and answer comments from your channels in one place, with saved replies for the questions you get every week.',
		sections: [
			{
				title: 'Comments from your channels in one list',
				body: 'Community brings comments into one inbox, so you can answer people without visiting each network.',
				points: [
					'One inbox for comments',
					'No switching between apps',
					'Answer without leaving PostMovo'
				],
				aside: {
					label: 'Answer a comment',
					rows: [
						{
							text: 'Open Community'
						},
						{
							text: 'Pick a comment'
						},
						{
							text: 'Write your answer and send it'
						}
					]
				}
			},
			{
				title: 'Saved replies for questions you answer often',
				body: 'Save a reply you write often and insert it with a click. It suits the questions that come back every week.',
				points: [
					'Save a reply once',
					'Insert it with a click',
					'Handy for prices, links and opening hours'
				],
				aside: {
					label: 'Replies worth saving',
					rows: [
						{
							text: 'Where can I buy this?',
							note: 'Link to the shop'
						},
						{
							text: 'When is the next video?',
							note: 'Your posting days'
						},
						{
							text: 'Do you ship abroad?',
							note: 'Shipping terms'
						}
					]
				}
			},
			{
				title: 'Keep up when comments pile up',
				body: 'Sort posts by the most recent or by the most unanswered comments, and filter by channel or status. When you have dealt with a post, mark all its comments as answered.',
				points: [
					'Sort by recent or most unanswered',
					'Filter by channel and status',
					'Mark all as answered'
				],
				aside: {
					label: 'Clear a busy inbox',
					rows: [
						{
							text: 'Sort by most unanswered'
						},
						{
							text: 'Answer with a saved reply where one fits'
						},
						{
							text: 'Mark the rest as answered'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Which networks does Community work with?',
				answer: [
					'The channels marked as available on this page. More join as each network approves the PostMovo app.'
				]
			},
			{
				question: 'What are saved replies?',
				answer: ['Answers you write once and keep. Insert one into a reply with a click.']
			},
			{
				question: 'Can I hide a comment?',
				answer: ['Yes. From the inbox you can reply to a comment, hide it or mark it as answered.']
			},
			{
				question: 'Is Community included in the price?',
				answer: ['Yes. It is part of every plan, the Free plan included.']
			}
		]
	},
	insights: {
		headline: 'Social media analytics you can read in ten minutes',
		lead: 'See how your channels and posts are doing, find what worked, and export a report when you need one.',
		sections: [
			{
				title: 'The numbers that matter for each channel',
				body: 'Insights shows views, engagement, followers, watch time and shares for your channels, so you can tell whether a week went up, down or stayed flat.',
				points: ['Views and engagement', 'Follower change', 'Watch time and shares'],
				aside: {
					label: 'What Insights shows',
					rows: [
						{
							text: 'Views',
							note: 'How often posts were seen'
						},
						{
							text: 'Engagement',
							note: 'How people responded'
						},
						{
							text: 'Followers',
							note: 'Who chose to see more'
						},
						{
							text: 'Watch time',
							note: 'How long people stayed'
						}
					]
				}
			},
			{
				title: 'Find the posts that worked',
				body: 'A table lists each post with its numbers. Sort it by views, likes, comments or engagement rate to see your best posts, then make more like them.',
				points: ['A table of your posts', 'Sort to find the best ones', 'See what each post did'],
				aside: {
					label: 'A weekly check',
					rows: [
						{
							text: 'Compare this week with the week before'
						},
						{
							text: 'Sort the post table'
						},
						{
							text: 'Write down what to try next'
						}
					]
				}
			},
			{
				title: 'Reports you can hand to someone',
				body: 'Export a report as a PDF or Markdown file. You can also turn a summary into a post to share your progress.',
				points: ['PDF reports', 'Markdown reports', 'Turn a summary into a post'],
				aside: {
					label: 'Export as',
					rows: [
						{
							text: 'PDF',
							note: 'To send or print'
						},
						{
							text: 'Markdown',
							note: 'To paste into your notes'
						},
						{
							text: 'Post',
							note: 'To share your progress'
						}
					]
				}
			},
			{
				title: 'A posting goal you can see',
				body: 'Set a weekly posting goal for each channel and watch your streak on Home. You know at a glance whether this week is on track.',
				points: ['A weekly goal for each channel', 'Your current streak', 'A scorecard on Home'],
				aside: {
					label: 'On the Home scorecard',
					rows: [
						{
							text: 'Posting goal',
							note: 'What you set out to post each week'
						},
						{
							text: 'Streak',
							note: 'Weeks in a row with a post sent'
						},
						{
							text: 'Comment score',
							note: 'How well you keep up with comments'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Which networks does Insights cover?',
				answer: [
					'The channels marked as available on this page. More join as each network approves the PostMovo app.'
				]
			},
			{
				question: 'Can I export my analytics?',
				answer: ['Yes. Export a report as a PDF or Markdown file.']
			},
			{
				question: 'Can an AI agent read my analytics?',
				answer: [
					'Yes. An AI agent connected to the PostMovo MCP server can read the numbers of each post, so you can ask it which posts did best.',
					'YouTube’s numbers are the exception: you see them in PostMovo, and connected agents don’t.'
				]
			},
			{
				question: 'Is Insights included in the price?',
				answer: ['Yes. It is part of every plan, the Free plan included.']
			}
		]
	},
	collaborate: {
		headline: 'Social media collaboration with approvals built in',
		lead: 'Bring your team into one workspace, decide who writes, who approves and who only looks, and let nothing go out before it has been reviewed.',
		sections: [
			{
				title: 'Bring the whole team for one price',
				body: 'PostMovo is priced per connected channel, not per person. On the Team plan you can invite as many people as you need, and the bill only changes when you add channels to your plan.',
				points: [
					'Unlimited team members on the Team plan',
					'No fee per person',
					'One price per connected channel'
				],
				aside: {
					label: 'On the Team plan',
					rows: [
						{
							text: 'Connected channels',
							note: 'Billed per channel'
						},
						{
							text: 'Team members',
							note: 'No charge'
						},
						{
							text: 'Workspaces',
							note: 'Several'
						}
					]
				}
			},
			{
				title: 'A role for everyone',
				body: 'Give each person the access they need. Admins manage the workspace, editors write and schedule, approvers review posts, and viewers can look without changing anything.',
				points: [
					'Admin, Editor, Approver and Viewer',
					'Approvers suit clients',
					'Viewers cannot change posts'
				],
				aside: {
					label: 'Roles',
					rows: [
						{
							text: 'Admin',
							note: 'Manages the workspace'
						},
						{
							text: 'Editor',
							note: 'Writes and schedules'
						},
						{
							text: 'Approver',
							note: 'Reviews and approves'
						},
						{
							text: 'Viewer',
							note: 'Looks, changes nothing'
						}
					]
				}
			},
			{
				title: 'Review before anything goes out',
				body: 'An editor sends a post to an approver, and it waits under Approvals on the Publish page until it is approved. A workspace can also require a review for every post, which suits client work.',
				points: [
					'Send a post for review',
					'One Approvals tab for what is waiting',
					'Require a review for every post'
				],
				aside: {
					label: 'An approval',
					rows: [
						{
							text: 'An editor writes a post and sends it for review'
						},
						{
							text: 'The approver opens Approvals and approves it'
						},
						{
							text: 'The post goes out at its scheduled time'
						}
					]
				}
			},
			{
				title: 'Agents draft, people decide',
				body: 'An AI agent connected over MCP can prepare posts for the team. Allow it one workspace or all of them, and review what it writes before anything is published.',
				points: ['AI agents over MCP', 'One workspace or all of them', 'Review before publishing'],
				aside: {
					label: 'With an AI agent',
					rows: [
						{
							text: 'Connect the agent to PostMovo'
						},
						{
							text: 'Ask it for drafts'
						},
						{
							text: 'Review them, then schedule'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'How much does a team member cost?',
				answer: [
					'Nothing. Plans are priced per connected channel, and the Team plan has unlimited team members.'
				]
			},
			{
				question: 'Can someone approve posts without being able to write them?',
				answer: [
					'Yes. An approver reviews and approves posts but cannot write or publish them, which suits a client or a manager.'
				]
			},
			{
				question: 'Where do posts waiting for approval appear?',
				answer: [
					'Under Approvals on the Publish page, which lists every post that is waiting for a decision.'
				]
			},
			{
				question: 'Which plan includes approvals?',
				answer: [
					'The Team plan. It adds unlimited team members, access levels, content approval and several workspaces.'
				]
			}
		]
	}
};

export type FeaturesMessages = typeof features;
export default features;
