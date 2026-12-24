import type en from '../en/channels';

// Texts of the channels page (`index`) and of each channel's page (`page`). Words in braces are
// filled in by the page; keep them as they are: `{name}`, `{formats}`, `{formatsText}`, `{names}`
// ("A, B 및 C"), `{open}` ("A, B 또는 C"), `{count}`, `{free}`, `{pricing}`.
// One set of sentences serves every channel, so no particle that depends on the final sound
// (은/는, 이/가, 을/를, 와/과, 로/으로) may follow `{name}`, `{formats}`, `{formatsText}`,
// `{names}` or `{open}`. Put a noun in between ("{name} 채널은", "{formatsText} 예약을") or use
// 에, 에서, 에도, 입니다, which fit every name.
// A network that approves the app is 플랫폼, as on the home page; elsewhere a network is SNS.
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '채널 {count}개',
		title: '모든 채널을 캘린더 하나로',
		lead: '게시물과 동영상을 {count}개 SNS에 예약하고, SNS마다 맞는 버전을 만들고, 성과를 확인하세요. 일부 플랫폼은 먼저 PostMovo 앱을 승인해야 고객이 연결할 수 있으며, 승인이 나는 대로 차례로 엽니다.',
		// The mark on each channel's card.
		availableNow: '지금 이용 가능',
		openingSoon: '오픈 예정',
		band: {
			title: '게시물 하나로 모든 채널에',
			text: '채널을 연결하고 몇 분 만에 첫 게시물을 예약하세요. 채널 {free}개까지 무료입니다.'
		},
		faq: [
			{
				question: '지금 연결할 수 있는 채널은 무엇인가요?',
				answer: [
					'지금은 {names} 채널을 연결할 수 있습니다. 나머지는 각 플랫폼이 PostMovo 앱을 승인하는 대로 열리며, 진행 상황은 채널별 페이지에서 확인할 수 있습니다.'
				]
			},
			{
				question: 'PostMovo는 왜 각 플랫폼의 승인을 받아야 하나요?',
				answer: [
					'많은 플랫폼이 사용자를 대신해 게시하는 앱을 미리 심사합니다. PostMovo는 이런 채널을 심사가 끝난 뒤에만 열기 때문에, 연결한 채널은 안내한 그대로 작동합니다.'
				]
			},
			{
				question: '같은 콘텐츠를 여러 채널에 게시할 수 있나요?',
				answer: [
					'네. 게시물을 하나 작성하고 채널을 고른 다음, 예약하기 전에 채널마다 텍스트, 미디어, 설정을 따로 정하면 됩니다.'
				]
			},
			{
				question: '채널 하나당 요금은 얼마인가요?',
				answer: ['{pricing}']
			},
			{
				question: '찾는 SNS가 없나요?',
				answer: ['앱의 채널 연결 창에서 요청해 주세요.']
			}
		]
	},
	page: {
		title: '{name} 예약 게시 도구: {formatsText}',
		lead: '{name} {formatsText} 예약을 한꺼번에 처리하고, 초안은 AI 에이전트에 맡기고, 모든 댓글은 대시보드 하나에서 관리하세요. PostMovo는 AI 초안 작성과 실제 분석 데이터를 함께 제공하므로, 일일이 챙기지 않아도 {name} 채널이 꾸준히 돌아갑니다.',
		leadPublish:
			'{name} {formatsText} 예약을 한꺼번에 처리하고, 초안은 AI 에이전트에 맡기고, 다른 채널과 함께 캘린더 하나에서 확인하세요. 일일이 챙기지 않아도 {name} 채널이 꾸준히 돌아갑니다.',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: '지금 이용 가능',
		opensWhenApproved: '{name}에서 PostMovo 앱을 승인하면 열립니다',
		// Names the four cards under the headline for screen readers.
		cardsLabel: '{name} 기능',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: '{name} 게시물 대량 예약',
				text: '{formatsText} 한 달 치를 몇 분 만에 대기열에 넣으세요. {name} 전용 게시 시간을 정해 두면, 알림을 맞추거나 막판에 서두르지 않아도 PostMovo가 채널에 꾸준히 게시합니다.'
			},
			planner: {
				title: 'AI 기반 {name} 콘텐츠 플래너',
				text: 'Claude, ChatGPT, Codex에 {name} 게시물 일주일 치를 요청하세요. 내 말투로 캡션을 써서 캘린더에 초안으로 올려 두므로 바로 검토할 수 있습니다.'
			},
			inbox: {
				title: '모든 {name} 댓글에 수신함 하나에서 답하기',
				text: '탭을 오가는 일은 그만두세요. PostMovo 안에서 {name} 댓글을 읽고 답할 수 있습니다. 저장된 답글과, 내 답이 필요한 댓글만 보여 주는 필터도 있습니다.'
			},
			everyNetwork: {
				title: '{name}에도 다른 모든 SNS에도 게시',
				text: '한 번만 작성하고, 같은 게시물을 {name} 채널과 다른 채널에 맞는 버전으로 만드세요. 버전마다 텍스트, 미디어, 설정을 따로 정할 수 있습니다.'
			},
			analytics: {
				title: '실제로 도움이 되는 {name} 분석',
				text: '어떤 {name} 게시물이 조회수와 참여도를 끌어올리는지 확인하고, 공정하게 비교해 이미 통하는 콘텐츠를 더 예약하세요.'
			},
			teams: {
				title: '팀을 위한 도구',
				text: '팀원을 초대하고 누가 {name} 게시물을 작성하고 누가 승인할지 정하세요.'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: '{name} 게시물 기획과 예약, 참여도 높이기까지 앱 하나로',
			text: '{name} 예약 게시 도구라면 제시간에 올리는 것 이상을 해내야 합니다. PostMovo는 AI 에이전트, 공유 콘텐츠 캘린더, 댓글 수신함, 실제 수치를 한데 묶어, {name} 마케팅 업무 전체를 창 다섯 개가 아닌 하나에서 처리하게 해 줍니다.',
			textPublish:
				'{name} 예약 게시 도구라면 제시간에 올리는 것 이상을 해내야 합니다. PostMovo는 AI 에이전트, 공유 콘텐츠 캘린더, 팀 승인을 한데 묶어, {name} 업무 전체를 창 다섯 개가 아닌 하나에서 처리하게 해 줍니다.',
			allInOne: {
				title: '올인원 {name} 마케팅 도구',
				text: '주간·월간 캘린더에서 {formatsText} 예약을 잡고, AI로 캡션 초안을 쓰고, 팀원과 승인하세요. 이 모든 일을 실제로 결과물을 내는 팀을 위해 만든 창 하나에서 합니다.'
			},
			ai: {
				title: 'AI로 {name} 콘텐츠 제작에 속도를',
				text: '빈 작성 창 앞에서 막막해할 일은 이제 없습니다. Claude, ChatGPT, Codex를 MCP로 연결하면 내 어조에 맞춰 {name} 캡션을 써서 콘텐츠 캘린더에 올려 줍니다. 바로 예약하거나 검토하면 됩니다.'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: '{name} 콘텐츠를 모든 SNS에 교차 게시',
				text: '게시물 하나를 작성해 클릭 한 번으로 {names}에 게시하세요. SNS마다 캡션, 미디어, 설정이 따로 적용됩니다.'
			},
			approvals: {
				title: '스프레드시트 없는 팀 승인',
				text: '편집자, 검토자, 클라이언트를 초대하세요. 누가 {name} 게시물을 작성하고 누가 승인할지 정해 두고, 채팅방에서 승인을 재촉하는 일은 그만두세요.'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: '{name}에서 통하는 콘텐츠 파악하기',
				text: '게시물별 조회수와 참여도를 확인하고, 정렬해서 성과가 좋은 게시물을 찾고, 비슷한 콘텐츠를 더 예약하세요.'
			},
			inbox: {
				title: '수신함 하나에 모두',
				text: '{name} 채널을 팔로워의 반응이 돌아오는 채널들과 나란히 두고, 댓글에는 수신함 하나에서 답하세요.'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt: '봄 신메뉴를 주제로 다음 주 {name} 게시물을 계획하고, 다음 빈 시간대에 예약해 줘.',
			reply: '{name} 게시물 5개의 초안을 작성해 월요일부터 금요일까지 대기열에 추가했습니다.',
			firstPost: '봄이 왔어요, 새 메뉴도 함께요 🌸',
			secondPost: '비하인드: 첫 일출 촬영 현장'
		},
		youtube: {
			ai: 'Claude, ChatGPT, Codex를 MCP로 연결하면 내 어조에 맞춰 YouTube 제목과 설명을 써서 초안으로 저장해 줍니다. 업로드는 매번 PostMovo에서 직접 승인합니다.',
			prompt: '봄 신메뉴를 주제로 다음 주 YouTube 동영상을 계획하고, 초안으로 저장해 줘.',
			reply:
				'월요일부터 금요일까지 YouTube 초안 5개를 저장했습니다. PostMovo에서 열어 하나씩 승인해 주세요.',
			bulk: 'YouTube 대기열에 게시물을 원하는 만큼 추가하거나, 초안을 캘린더로 드래그하세요. AI 에이전트가 한 주 분량의 초안을 준비하면 하나씩 직접 승인하면 됩니다.',
			assistant:
				'어시스턴트는 초안까지 준비할 수 있습니다. PostMovo MCP 서버에 연결해 YouTube 초안을 요청한 뒤, PostMovo에서 초안을 열어 직접 예약하거나 게시하세요. YouTube 댓글, 수치, 채널 정보는 어시스턴트가 볼 수 없습니다.',
			api: '네, 초안용 API가 있습니다. REST API, SDK, CLI로 동영상, 제목, 설명이 담긴 YouTube 초안을 만들 수 있습니다. 업로드는 매번 PostMovo에서 직접 승인하며, 게시되면 웹훅으로 알려 줍니다.'
		},
		limits: {
			title: '{name} 글자 수와 미디어 제한',
			text: '{name} 게시물 하나에 담을 수 있는 양입니다. 예약하기 전에 PostMovo가 모든 게시물을 이 제한과 비교해 확인합니다.',
			rows: {
				text: '글자 수',
				images: '게시물당 이미지',
				video: '동영상',
				comments: 'PostMovo에서 댓글 관리',
				insights: '인사이트 수치',
				deletes: '게시된 글 삭제'
			},
			yes: '지원',
			no: '미지원',
			all: '전체 미디어 제한'
		},
		networks: {
			facebook: {
				connect: 'Facebook으로 로그인하고 관리 중인 페이지를 선택하세요.',
				rule: '게시물 하나에 사진 여러 장이나 동영상 하나를 넣을 수 있습니다. 스토리에는 사진 한 장이나 동영상 하나만 들어갑니다.'
			},
			instagram: {
				connect:
					'비즈니스 또는 크리에이터 계정이 필요합니다. Instagram으로 로그인하거나, 계정이 페이지와 연결되어 있다면 Facebook으로 로그인하세요.',
				rule: '캐러셀에는 사진과 동영상을 섞을 수 있습니다. 스토리는 문구 없이 게시됩니다.'
			},
			threads: {
				connect: 'Threads 계정으로 로그인하세요.',
				rule: '이모지 하나는 두 글자 이상으로 계산됩니다. 긴 글은 여러 개로 이어서 게시할 수 있습니다.'
			},
			linkedin: {
				connect: 'LinkedIn으로 로그인하고 내 프로필이나 관리 중인 페이지에 게시하세요.',
				rule: '이미지와 동영상 외에 PDF, Word, PowerPoint 문서도 첨부할 수 있습니다. 이어지는 게시물은 댓글로 표시됩니다.'
			},
			bluesky: {
				connect:
					'핸들과 앱 비밀번호를 입력하세요. 비밀번호는 Bluesky의 Settings › Privacy and security › App passwords에서 만듭니다.',
				rule: '게시물 하나에는 이미지나 동영상 하나 중 한 가지만 넣을 수 있습니다. 움직이는 GIF는 동영상으로 게시됩니다.'
			},
			x: {
				connect: 'X로 로그인하세요. X에 게시하려면 PostMovo 유료 요금제가 필요합니다.',
				rule: '링크는 길이와 상관없이 같은 글자 수로 계산됩니다. X Premium 계정은 훨씬 긴 글을 쓸 수 있습니다.'
			},
			tiktok: {
				connect: 'TikTok 개인 계정이나 비즈니스 계정으로 로그인하세요.',
				rule: '게시물은 동영상 하나 또는 사진 묶음이며, 글만 올릴 수는 없습니다.'
			},
			youtube: {
				connect: 'Google로 로그인하고 채널을 선택하세요.',
				rule: '한 번에 제목이 있는 동영상 하나를 올립니다. 짧은 세로형 또는 정사각형 동영상은 Shorts로 게시됩니다.'
			},
			googlebusiness: {
				connect: '프로필을 관리하는 Google 계정으로 로그인하고 위치를 선택하세요.',
				rule: '소식은 혜택이나 이벤트로도 올릴 수 있습니다. Google이 하나씩 검토한 뒤에 표시됩니다.'
			},
			pinterest: {
				connect: 'Pinterest 비즈니스 계정을 연결하세요.',
				rule: '모든 핀은 내 보드 중 하나에 저장되며, 동영상 핀에는 커버 이미지가 필요합니다.'
			},
			mastodon: {
				connect: '서버 주소를 입력하고 그 서버에서 로그인하세요.',
				rule: '링크는 길이와 상관없이 같은 글자 수로 계산됩니다. 서버가 자체 제한을 둘 수 있습니다.'
			},
			discord: {
				connect: '관리 중인 서버에 PostMovo 봇을 추가하거나 웹훅 주소를 붙여 넣으세요.',
				rule: 'PostMovo는 여기서 메시지를 보내기만 하며, 답장은 Discord에 남습니다.'
			},
			telegram: {
				connect:
					'PostMovo 봇을 채널이나 그룹에 게시 권한이 있는 관리자로 추가한 다음, 그곳에서 명령 하나를 보내세요.',
				rule: '사진이나 동영상 아래의 글은 제한이 더 짧습니다. 넘치는 부분은 두 번째 메시지로 이어집니다.'
			},
			slack: {
				connect: 'Slack 워크스페이스에서 PostMovo를 허용한 다음 게시할 채널을 고르세요.',
				rule: '비공개 채널에는 먼저 PostMovo를 초대하세요. PostMovo는 게시물만 보내고 대화는 읽지 않습니다.'
			},
			tumblr: {
				connect: 'Tumblr로 로그인하세요. 다른 블로그를 고르지 않으면 기본 블로그에 게시됩니다.',
				rule: '게시물에는 이미지나 동영상 하나를 넣을 수 있습니다.'
			},
			wordpress: {
				connect:
					'사이트 주소, 사용자 이름, Users › Profile에서 만든 애플리케이션 비밀번호를 입력하세요.',
				rule: '글에는 제목이 필요합니다. Markdown은 제목, 목록, 링크로 바뀝니다.'
			},
			devto: {
				connect: 'DEV의 Settings › Extensions에 있는 API 키를 붙여 넣으세요.',
				rule: '글에는 제목이 필요하고 태그를 달 수 있습니다. 커버는 이미지 링크로 넣습니다.'
			},
			hashnode: {
				connect: '액세스 토큰을 붙여 넣으세요. 블로그에는 Hashnode Pro가 필요합니다.',
				rule: '글에는 제목이 필요하며, 선택한 블로그에 게시됩니다.'
			},
			nostr: {
				connect: '개인 키를 입력하세요. PostMovo는 키를 암호화해 보관합니다.',
				rule: '릴레이가 더 짧은 자체 제한을 둘 수 있습니다.'
			},
			twitch: {
				connect: 'Twitch로 로그인하세요. PostMovo는 내 채널의 채팅에 글을 씁니다.',
				rule: '메시지는 한 줄짜리 글이며 이미지는 넣을 수 없습니다.'
			},
			kick: {
				connect: 'Kick으로 로그인하세요. PostMovo는 내 채널의 채팅에 글을 씁니다.',
				rule: '메시지는 한 줄짜리 글이며 이미지는 넣을 수 없습니다.'
			},
			dribbble: {
				connect: 'Dribbble로 로그인하세요. 샷을 올릴 수 있는 계정이어야 합니다.',
				rule: '샷은 제목이 있는 4:3 이미지 한 장이며 태그를 달 수 있습니다.'
			},
			whop: {
				connect: 'Whop 개발자 대시보드의 API 키를 붙여 넣으세요.',
				rule: '모든 게시물은 선택한 포럼에 올라갑니다.'
			},
			listmonk: {
				connect: '서버 주소와 Admin › Users에서 만든 API 사용자를 입력하세요.',
				rule: '캠페인에는 제목과 수신 목록이 필요합니다.'
			},
			pixelfed: {
				connect: '서버 주소를 입력하고 그 서버에서 로그인하세요.',
				rule: '게시물은 사진 한 장 또는 앨범입니다. 서버가 자체 제한을 둘 수 있습니다.'
			},
			peertube: {
				connect:
					'서버 주소, 사용자 이름, 비밀번호를 입력하세요. PostMovo는 비밀번호를 보관하지 않습니다.',
				rule: '동영상에는 제목과 채널이 필요합니다. 서버가 처리를 마치면 표시됩니다.'
			},
			lemmy: {
				connect: '서버 주소, 사용자 이름, 비밀번호를 입력하세요.',
				rule: '모든 게시물에는 제목과 커뮤니티가 필요하고 그 커뮤니티의 규칙이 적용됩니다. 내용은 글, 링크 또는 이미지 한 장입니다.'
			},
			piefed: {
				connect: '서버 주소, 사용자 이름, 비밀번호를 입력하세요.',
				rule: '모든 게시물에는 제목과 커뮤니티가 필요하고 그 커뮤니티의 규칙이 적용됩니다. 내용은 글, 링크 또는 이미지 한 장입니다.'
			}
		},
		band: {
			title: '{name} 운영의 번거로움을 덜어 내세요',
			text: '한 달 치 {name} 게시물을 미리 작성해 알맞은 시간에 올라가도록 예약하고, 좋아하는 일에 더 많은 시간을 쓰세요.'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: 'PostMovo로 {name} 자동 게시를 설정하려면 어떻게 하나요?',
				answer:
					'채널 메뉴에서 {name} 계정을 연결하고 게시 시간을 정한 다음, {name} 대기열에 게시물을 추가하세요. 게시물마다 다음 빈 시간에 배정되고, 그 시간이 되면 PostMovo가 게시합니다.'
			},
			bulk: {
				question: '{name} 게시물 여러 개를 한 번에 예약하려면 어떻게 하나요?',
				answer:
					'{name} 대기열에 게시물을 원하는 만큼 추가하거나, 초안을 캘린더로 드래그하세요. AI 에이전트에 한 주 전체의 계획과 예약을 한 번에 요청할 수도 있습니다.'
			},
			formats: {
				question: '{name}에 무엇을 게시할 수 있나요?',
				answer:
					'{formats}입니다. 작성 화면에는 {name}에서 지원하는 설정이 표시되고, 예약하기 전에 글자 수와 미디어 제한을 확인해 줍니다.'
			},
			available: {
				question: '지금 {name} 채널을 연결할 수 있나요?',
				answerOpen: '네. {name} 채널은 지금 바로 연결할 수 있습니다.',
				answerDraft:
					'네. {name} 채널은 지금 바로 연결할 수 있습니다. {name}에서 직접 게시를 심사하는 동안에는 게시물이 {name} 받은편지함에 초안으로 도착하고, 앱에서 직접 게시하면 됩니다.',
				answerLater:
					'{name} 채널은 {name}에서 PostMovo 앱을 승인하면 열립니다. 지금은 {open} 채널부터 무료로 시작하고, {name} 채널은 열리는 대로 연결하세요.'
			},
			free: {
				question: '무료 {name} 예약 게시 도구가 있나요?',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} 채널은 유료 플랜에 포함됩니다. 요금은 채널당 월 {price}부터이며, 연간 결제 시 월 {yearly}부터입니다. 무료 플랜으로는 다른 채널을 {free}개까지 연결할 수 있습니다.'
			},
			analytics: {
				question: 'PostMovo는 어떤 {name} 분석 데이터를 보여 주나요?',
				answer:
					'{name} 채널과 게시물별 조회수, 참여도, 팔로워 증감을 보여 주며, 내보낼 수 있는 리포트도 제공합니다.'
			},
			assistant: {
				question: 'Claude 같은 AI 어시스턴트에서 {name} 게시물을 예약할 수 있나요?',
				answer:
					'네. 어시스턴트를 PostMovo MCP 서버에 연결하고 {name} 게시물 초안 작성이나 예약을 요청하세요. 모든 게시물은 캘린더에 표시되므로 먼저 검토할 수 있습니다.'
			},
			api: {
				question: 'PostMovo에 {name} 예약용 공개 API가 있나요?',
				answer:
					'네. REST API, SDK, CLI로 앱과 똑같은 방식으로 {name} 게시물을 만들고 예약할 수 있으며, 게시되면 웹훅으로 알려 줍니다.'
			}
		}
	}
};

export default channels;
