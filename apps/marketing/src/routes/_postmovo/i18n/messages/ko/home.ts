import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are.
const home: typeof en = {
	meta: {
		title: 'SNS 예약 업로드 및 관리 툴, {trial}일 무료 - PostMovo',
		description:
			'캘린더 하나로 게시물과 동영상을 {count}개 SNS에 예약하세요. 직접 해도 되고 ChatGPT나 Claude에 맡겨도 됩니다. 처음 {trial}일은 무료입니다.'
	},
	hero: {
		title: '소셜 미디어 예약과 게시를 [한곳에서]',
		sub: '게시물을 한 번만 작성해 {count}개 SNS에 예약하고, 댓글에 답하고, 성과를 확인하세요. 직접 해도 좋고, ChatGPT나 Claude에 맡겨도 좋습니다.',
		cta: '무료로 시작하기',
		note: '처음 {trial}일 무료',
		channelsLabel: '지원 채널'
	},
	film: {
		watch: '영상 보기',
		title: '{seconds}초로 보는 PostMovo',
		description:
			'내레이션 없는 짧은 영상입니다. 게시물을 한 번 작성해 SNS마다 다듬고, 하나의 캘린더에서 모두 발행합니다. 영상 예약과 댓글 답변은 AI 어시스턴트에게 맡기고, 휴대폰에서도 똑같이 관리하며, 성과를 확인하고, 내 서버에서 직접 운영할 수도 있습니다.'
	},
	core: {
		heading: '핵심 기능',
		learnMore: '자세히 보기',
		publish: {
			label: '게시',
			title: '한 주를 계획하고 예약한 시간에 게시하세요',
			text: '모든 게시물을 캘린더 하나에서 확인하세요. 채널마다 대기열과 게시 시간을 정해 두면 PostMovo가 제시간에 게시합니다.'
		},
		create: {
			label: '제작',
			title: '아이디어는 모두 모아 두고, 좋은 것은 게시물로',
			text: '아이디어가 떠오르는 순간 저장하고 태그를 붙여 두었다가, 준비되면 게시물로 만드세요.'
		},
		community: {
			label: '수신함',
			title: '댓글에 한곳에서 답하세요',
			text: '여러 채널의 댓글을 목록 하나에서 읽고 답하세요. 매주 받는 질문에는 저장해 둔 답글을 쓰면 됩니다.'
		},
		insights: {
			label: '분석',
			title: '어떤 게시물이 통하는지 확인하세요',
			text: '채널과 게시물의 성과를 살펴보고, 반응이 좋았던 콘텐츠를 찾고, 필요할 때 리포트로 내보내세요.'
		}
	},
	more: {
		heading: '그 밖의 기능',
		collaborate: {
			title: '협업',
			text: '팀을 워크스페이스 하나에 초대해 역할을 나누고, 게시물이 승인을 받은 뒤에 나가도록 하세요.'
		},
		agents: {
			title: 'AI 어시스턴트',
			text: 'ChatGPT, Claude, Cursor 등 여러 어시스턴트를 연결하세요. 내 워크스페이스에서 게시물 초안을 쓰고 예약해 줍니다.'
		},
		api: {
			title: 'API와 자동화',
			text: 'REST API, 웹훅, TypeScript SDK, CLI, n8n 노드로 원하는 작업을 모두 자동화하세요.'
		}
	},
	channels: {
		title: '채널을 연결하세요'
	},
	assistant: {
		eyebrow: 'MCP · API · 에이전트',
		title: '[AI 어시스턴트]에서 계획하고 게시하세요',
		text: 'PostMovo를 ChatGPT나 Claude에 연결하고 대화로 게시를 관리하세요. 연결할 때 워크스페이스 하나만 허용할지 모두 허용할지 선택합니다.',
		askLabel: '질문:',
		ask: '“이번 달에 성과가 가장 좋았던 게시물은?” 어시스턴트가 PostMovo에서 수치를 읽어 옵니다.',
		planLabel: '계획:',
		plan: '반응이 좋았던 콘텐츠를 다음 주 게시물로 만듭니다.',
		postLabel: '게시:',
		post: '게시물은 정해 둔 시간에 맞춰 대기열에 들어갑니다.',
		learnMore: '자세히 보기',
		docs: '문서 보기',
		chatPrompt:
			'이번 주 Shorts 3개를 YouTube, TikTok, Instagram에 하루에 하나씩 오후 6시로 예약해 줘.',
		chatReply:
			'완료했습니다. 동영상 3개를 찾아 SNS별로 캡션을 쓰고, 월·수·금 오후 6:00에 예약해 두었습니다. YouTube에 올릴 동영상은 PostMovo에서 승인해 주세요.',
		chatDone: 'PostMovo에 예약됨',
		chatApp: {
			using: 'PostMovo 사용 중',
			newChat: '새 채팅',
			search: '채팅 검색',
			library: '라이브러리',
			ask: '무엇이든 물어보세요'
		}
	},
	youtube: {
		title: 'YouTube 업로드와 답글은 매번 직접 승인합니다',
		text: 'PostMovo는 YouTube API Services로 동영상을 게시하고 댓글과 수치를 보여 줍니다. 직접 승인하기 전에는 YouTube로 아무것도 전송되지 않습니다.',
		approve: {
			title: '동영상마다 직접 확인',
			text: 'PostMovo에 로그인해 동영상, 제목, 설정을 확인하고 직접 예약하거나 게시합니다. 댓글에 다는 답글도 매번 직접 보냅니다.'
		},
		assistants: {
			title: 'AI 어시스턴트와 앱은 승인을 기다립니다',
			text: 'ChatGPT, Claude, API, CLI, n8n이 YouTube에 예약한 내용은 PostMovo에서 승인할 때까지 게시되지 않습니다. 동영상, 텍스트, 설정이 바뀌면 다시 승인해야 합니다.'
		},
		data: {
			title: '데이터를 볼 수 있는 대상은 직접 정합니다',
			text: '어시스턴트나 앱은 연결을 허용했을 때만, 선택한 워크스페이스에서만 YouTube 채널, 댓글, 수치를 볼 수 있습니다. 액세스 권한은 언제든지 해제할 수 있습니다.'
		},
		privacy: '개인정보 처리방침 보기',
		docs: '승인 방식 알아보기'
	},
	resources: {
		eyebrow: '리소스',
		title: '배우고, 만들고, 도움받기',
		text: '더 좋은 게시물을 위한 가이드, PostMovo로 개발하기 위한 문서, 그리고 필요할 때 받는 도움.'
	},
	facts: {
		eyebrow: '숨기는 것 없이',
		title: '숫자부터 알려 드립니다',
		text: '가입하기 전에 PostMovo로 할 수 있는 일과 요금을 확인하세요.',
		button: '요금제 보기',
		networks: '개 소셜 네트워크에 게시',
		assistants: '개 AI 어시스턴트와 에이전트 연결 가능',
		trial: '일 동안 무료 체험',
		price: '채널 {essentialsChannels}개 월 요금, 연간 결제 시 연 {yearly}'
	},
	cta: {
		title: '소셜 미디어를 [일정대로] 게시하세요',
		note: '처음 {trial}일은 무료이고, 가입에는 카드가 필요 없습니다.'
	},
	faq: {
		title: '자주 묻는 질문',
		items: [
			{
				question: 'PostMovo는 무엇인가요?',
				answer: [
					'PostMovo는 소셜 미디어 예약 게시 도구입니다. 게시물을 한 번 작성하고 채널을 고르면 채널마다 예약한 시간에 게시합니다. 댓글과 성과도 같은 곳에서 확인할 수 있습니다.',
					'ChatGPT나 Claude 같은 AI 어시스턴트에 게시물 계획, 작성, 예약을 맡길 수도 있습니다. 모든 게시물은 캘린더 하나에 모입니다.'
				]
			},
			{
				question: 'PostMovo는 어떤 SNS를 지원하나요?',
				answer: [
					'PostMovo는 {channels}에 게시합니다.',
					'이 가운데 {live}개는 지금 연결할 수 있으며, YouTube, Discord, Bluesky, Mastodon, Tumblr, WordPress가 여기에 포함됩니다. 나머지는 각 플랫폼이 PostMovo 앱을 승인하는 대로 열립니다.'
				]
			},
			{
				question: '같은 콘텐츠를 여러 SNS에 한 번에 게시할 수 있나요?',
				answer: [
					'네. 게시물을 한 번 작성하고 채널을 고르면 PostMovo가 채널마다 별도 버전을 만들어 줍니다. 그래서 게시 전에 SNS별로 캡션, 미디어, 설정을 바꿀 수 있습니다.'
				]
			},
			{
				question: 'ChatGPT나 Claude 같은 AI 어시스턴트가 PostMovo로 게시할 수 있나요?',
				answer: [
					'네. 어시스턴트에 MCP URL({mcpUrl}) 하나를 추가하고 PostMovo에 로그인한 뒤 워크스페이스 하나 또는 전체에 대한 액세스를 허용하세요. 그러면 어시스턴트가 채널 목록을 확인하고, 게시물 초안을 쓰고, 예약하고, 성과를 알려 줍니다.',
					'YouTube의 경우 동영상과 댓글 답글은 PostMovo에서 직접 승인할 때까지 게시되지 않습니다.'
				]
			},
			{
				question: 'PostMovo에 API와 웹훅이 있나요?',
				answer: [
					'네. 모든 계정에 게시물·미디어·채널용 REST API, 게시물·채널 이벤트용 웹훅, TypeScript SDK, CLI, n8n 노드가 포함됩니다.',
					'API로 보낸 YouTube 동영상과 답글도 PostMovo에서 직접 승인할 때까지 게시되지 않습니다.'
				]
			},
			{
				question: 'PostMovo는 어떤 분석 데이터를 보여 주나요?',
				answer: [
					'분석은 각 SNS의 공식 API에서 가져온 조회수, 참여도, 팔로워 수 등을 게시물별·채널별로 보여 줍니다. PDF 리포트로 내보내거나 요약을 게시물로 공유할 수 있습니다.'
				]
			},
			{
				question: '팀과 함께 쓸 수 있나요?',
				answer: [
					'네. Team과 Agency 플랜에는 팀원 무제한, 멤버별 접근 권한, 콘텐츠 승인이 포함되어 있어, 게시물이 나가기 전에 검토를 거치게 할 수 있습니다.'
				]
			},
			{
				question: 'PostMovo 요금은 얼마인가요?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
