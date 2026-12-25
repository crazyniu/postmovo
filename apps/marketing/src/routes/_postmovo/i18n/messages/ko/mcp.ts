import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'PostMovo MCP 서버',
		title: 'AI 에이전트를 위한 소셜 미디어 MCP 서버',
		bullets: [
			'Claude, ChatGPT, Cursor, Codex 등 모든 MCP 클라이언트 지원',
			'말만 하면 {count}개 SNS에 예약하고 게시',
			'프롬프트 하나와 브라우저 로그인이면 끝. API 키 불필요'
		],
		cta: '시작하기',
		docs: '문서 읽기',
		note: 'PostMovo MCP를 사용하면 AI 에이전트가 Model Context Protocol을 통해 내 PostMovo 계정을 이용할 수 있습니다. 항상 사람이 함께 확인해 주세요. [AI 에이전트별 가이드]도 살펴보세요.'
	},
	what: {
		title: '소셜 미디어 MCP 서버란?',
		text: '소셜 미디어 MCP 서버는 AI 어시스턴트가 나 대신 게시할 수 있게 해 줍니다. PostMovo 서버는 채널, 게시물, 미디어, 댓글, 수치를 도구로 제공하므로 Claude, ChatGPT, Cursor에 요청하면 초안 작성부터 예약과 게시까지 처리합니다.',
		ask: {
			title: '평소 말투로 요청하세요',
			text: '무엇을 언제 올릴지 AI에 말하세요. 글을 쓰고 예약하고 게시까지 해 줍니다.'
		},
		networks: {
			title: '한 번에 {count}개 SNS로',
			text: '대화 하나로 YouTube, TikTok, Instagram, LinkedIn, X 등에 게시하세요.'
		},
		connect: {
			title: '프롬프트로 한 번만 연결',
			text: '설치할 것이 없습니다. ChatGPT, Claude, Cursor, Codex에 프롬프트 하나를 주고 로그인하세요.'
		},
		schedule: {
			title: '미리 예약',
			text: 'AI에 일주일 치 콘텐츠와 시간을 계획해 달라고 하세요. PostMovo가 예정대로 게시합니다.'
		},
		results: {
			title: '성과와 댓글',
			text: 'AI가 게시물 수치와 수신함의 댓글을 읽고 답글도 달 수 있습니다.'
		},
		account: {
			title: '내 계정 안에서만',
			text: '연결할 때 내 PostMovo 계정으로 로그인합니다. 워크스페이스 하나만 허용하거나 모두 허용할 수 있습니다.'
		}
	},
	tools: {
		title: 'PostMovo MCP로 할 수 있는 일',
		text: 'AI가 사용할 수 있는 도구입니다. 읽기 전용은 내용을 조회할 때 쓰고, 전체 액세스에는 게시물을 바꾸거나 SNS로 보내는 도구가 추가됩니다.',
		tool: '도구',
		does: '기능',
		readOnly: '읽기 전용',
		full: '전체 액세스',
		yes: '예',
		no: '아니요',
		reference: '자세한 설명은 [도구 참고 문서]에 있습니다.',
		list: {
			list_workspaces: '사용할 수 있는 워크스페이스 목록 보기',
			list_accounts: '연결된 채널 목록 보기',
			list_posts: '상태나 날짜로 게시물 찾기',
			get_post: '게시물 하나와 채널별 버전 읽기',
			validate_post: 'SNS별 규칙에 맞는지 게시물 확인',
			suggest_next_slot: '다음 빈 게시 시간 찾기',
			get_post_metrics: '게시물 수치 읽기',
			list_inbox: '수신함의 댓글 읽기',
			create_post: '새 초안 저장',
			set_post_variants: '채널마다 버전 작성',
			upload_media_from_url: '링크로 미디어 첨부',
			add_post_to_queue: '채널 대기열에 게시물 추가',
			schedule_post: '정해진 시간에 게시물 예약',
			publish_post_now: '게시물 바로 게시',
			retry_failed_variants: 'SNS가 거부한 버전 다시 시도',
			reply_to_comment: '댓글에 답글 달기',
			pause_channel_queue: '채널 대기열 일시 중지'
		}
	},
	connect: {
		title: 'AI 에이전트를 PostMovo MCP 서버에 연결하는 방법',
		text: '프롬프트 하나를 붙여넣고 로그인한 다음 요청하세요. 몇 분이면 됩니다.',
		promptTitle: '에이전트에 이 프롬프트를 주세요',
		promptText: '모든 에이전트에 같은 프롬프트를 씁니다. 비밀 정보는 들어 있지 않습니다.',
		promptLabel: '설정 프롬프트',
		linkText: '클라이언트가 주소만 요구하나요? 이 링크를 붙여넣으세요.',
		linkLabel: 'PostMovo MCP 링크',
		signInTitle: '로그인하고 액세스 허용',
		signInText:
			'클라이언트가 브라우저에서 PostMovo 로그인 화면을 엽니다. 워크스페이스를 고르고 ‘액세스 허용’을 누른 다음 “연결된 채널을 보여 줘”라고 요청해 연결을 확인하세요.',
		points: ['복사할 API 키 없음', '워크스페이스 하나 또는 전체', 'PostMovo에서 언제든지 취소'],
		steps: [
			'설정 프롬프트를 복사합니다.',
			'에이전트에 붙여넣습니다. 서버를 추가하거나 어디를 클릭할지 알려 줍니다.',
			'클라이언트가 요청하면 PostMovo에 로그인하고 액세스를 허용합니다.',
			'에이전트에 게시를 요청합니다. 초안부터 시작하세요.'
		],
		setUp: '{name} 설정하기',
		taglines: {
			claude: '웹, 데스크톱, 휴대폰에서 Claude에 요청해 게시물을 계획하고 예약하세요.',
			chatgpt: 'ChatGPT 대화에서 초안을 쓰고 예약하고 게시하세요.',
			cursor: '방금 출시한 기능을 개발하던 편집기에서 바로 알리세요.'
		}
	},
	clients: {
		title: '클라이언트별 설치 안내',
		text: '대부분의 클라이언트는 같은 링크를 씁니다. 가이드마다 정확한 단계와 연결되지 않을 때의 해결 방법이 있습니다.',
		client: '클라이언트',
		where: '추가하는 곳',
		setup: '설정',
		guide: '{name} 가이드',
		guidesTitle: '에이전트별 설정 가이드',
		surfaces: {
			chatgpt: 'ChatGPT의 사용자 지정 커넥터',
			claude: '웹, 데스크톱, 휴대폰용 사용자 지정 커넥터',
			codex: 'config.toml의 원격 MCP',
			'claude-code': '터미널 명령 하나',
			cursor: 'Cursor의 mcp.json',
			'gemini-cli': 'Gemini CLI의 settings.json',
			'github-copilot': 'VS Code의 MCP 서버',
			'vs-code': 'MCP: Add Server',
			grok: '사용자 지정 커넥터 또는 Grok Build CLI',
			'grok-bot': 'HTTP API 스킬',
			openclaw: 'openclaw mcp',
			hermes: 'OAuth MCP 서버',
			opencode: 'opencode.json',
			perplexity: '원격 커넥터',
			devin: 'MCP Marketplace',
			antigravity: '로컬 브리지'
		}
	},
	cli: {
		title: 'MCP를 지원하지 않는 에이전트를 사용하나요?',
		text: '셸 명령을 실행하는 에이전트라면 PostMovo CLI를 쓸 수 있습니다. 모든 명령이 JSON을 출력할 수 있어 에이전트가 추측하지 않고 결과를 읽습니다. 봇과 직접 만든 앱은 API를 사용하면 됩니다.',
		cliDocs: 'CLI 문서',
		apiDocs: 'API 문서',
		agents: '모든 AI 에이전트'
	},
	orbit: {
		title: 'MCP 링크 하나로 모든 채널 운영',
		text: 'PostMovo에서 계정을 한 번만 연결하세요. 그러면 어떤 MCP 클라이언트에서든 그 계정에 게시할 수 있고, PostMovo가 정한 시간에 올립니다.'
	},
	security: {
		title: 'PostMovo MCP 서버는 안전한가요?',
		text: 'AI는 내가 승인한 권한으로 내 PostMovo 계정 안에서만 작동합니다.',
		oauth: {
			title: 'OAuth 로그인, API 키 불필요',
			text: '클라이언트가 브라우저에서 PostMovo 로그인 화면을 엽니다. 키나 비밀번호를 채팅에 붙여넣지 않습니다.'
		},
		access: {
			title: '읽기 전용 또는 전체 액세스',
			text: '클라이언트는 예약과 성과를 확인할 때 mcp:read를, 만들고 예약하고 게시할 때 mcp:full을 요청합니다. 어느 쪽인지 로그인 화면에 표시됩니다.'
		},
		channels: {
			title: '연결한 채널만',
			text: 'AI는 내 PostMovo 워크스페이스에 연결된 채널만 사용할 수 있으며 SNS별 규칙을 따릅니다.'
		},
		revoke: {
			title: '언제든지 취소',
			text: '클라이언트의 액세스 권한은 PostMovo에서 언제든지 취소할 수 있습니다. 초안은 캘린더에 남아 검토할 수 있습니다.'
		}
	},
	chats: {
		title: 'AI에 무엇을 요청할 수 있나요?',
		text: '소셜 계정을 운영하는 팀원에게 부탁할 만한 일이라면 무엇이든 됩니다. 대화 예시를 보세요.',
		claude: {
			prompt: '연결된 채널을 보여 주고, 채널마다 새 기능을 알리는 게시물 초안을 써 줘.',
			reply:
				'YouTube, TikTok, Instagram이 연결되어 있습니다. 채널마다 하나씩 초안 세 개를 저장했으니 검토해 주세요.',
			done: 'PostMovo에 초안으로 저장됨'
		},
		chatgpt: {
			prompt: '이번 주 동영상 세 개를 매일 오전 10시에 하나씩 YouTube에 예약해 줘.',
			reply:
				'완료했습니다. 월, 화, 수요일 오전 10시로 YouTube에 예약했습니다. PostMovo에서 동영상을 승인해 주세요.',
			done: 'PostMovo에 예약됨'
		},
		cursor: {
			prompt: '지난주 게시물 중 조회수가 가장 높은 건 뭐야? 새 댓글에 답글도 달아 줘.',
			reply:
				'출시 동영상의 조회수가 가장 높았습니다. 가격을 물어본 새 댓글 두 개에 답글을 달았습니다.',
			done: 'PostMovo에서 답글 완료'
		}
	},
	platforms: {
		title: 'AI로 어떤 플랫폼에 게시할 수 있나요?',
		text: 'PostMovo가 지원하는 모든 플랫폼, 모두 {count}개입니다.',
		availableNow: '(지금 이용 가능)',
		open: '그중 {live}개는 지금 이용할 수 있고, 나머지는 플랫폼이 PostMovo 앱을 승인하는 대로 열립니다.',
		youtube: 'YouTube에서는 모든 동영상과 댓글 답글이 PostMovo에서 승인할 때까지 기다립니다.',
		approval: '승인 방식 알아보기'
	},
	copy: {
		copy: '복사',
		copied: '복사됨',
		aria: '{label} 복사'
	},
	faq: {
		title: '자주 묻는 질문',
		items: [
			{
				question: 'MCP 서버란 무엇인가요?',
				answer: [
					'Model Context Protocol은 AI 어시스턴트가 앱에 연결하는 표준 방식입니다. MCP 서버는 앱의 기능을 어시스턴트가 호출할 수 있는 도구로 제공합니다. PostMovo 서버는 채널, 게시물, 미디어, 댓글, 수치를 제공합니다.'
				]
			},
			{
				question: 'MCP 링크를 비밀로 해야 하나요?',
				answer: [
					'아니요. {mcpUrl} 주소는 모두에게 같습니다. 액세스 권한은 링크가 아니라 PostMovo 계정 로그인으로 정해집니다.'
				]
			},
			{
				question: '어시스턴트는 어떤 권한을 받나요?',
				answer: [
					'허용하기 전에 로그인 화면에 표시됩니다. 예약과 성과를 확인하는 읽기 전용(mcp:read) 또는 만들고 예약하고 게시하는 전체 액세스(mcp:full)입니다. 클라이언트가 아무것도 지정하지 않으면 전체 액세스를 받으므로, 조회만 맡기려면 클라이언트 설정에서 mcp:read를 지정하세요. 연결을 워크스페이스 하나로 제한할 수 있고 PostMovo에서 언제든지 취소할 수 있습니다.'
				]
			},
			{
				question: '어시스턴트가 YouTube에 게시할 수 있나요?',
				answer: [
					'네. 다른 SNS와 마찬가지로 제목과 설명을 쓰고 동영상을 추가해 예약합니다. YouTube 규칙은 업로드마다 사용자의 승인을 요구하므로 PostMovo가 동영상 승인을 요청하고, 승인하면 정해진 시간에 게시합니다.',
					'댓글 답글도 마찬가지로 PostMovo에서 직접 보낼 때까지 기다립니다.'
				]
			},
			{
				question: '클라이언트가 OAuth 클라이언트 ID를 요구합니다. 무엇을 입력하나요?',
				answer: [
					'어떤 이름이든 됩니다. 예를 들어 ChatGPT에서는 ChatGPT를 입력하고 시크릿은 비워 두세요. Claude, Cursor, VS Code, Gemini CLI는 자동으로 등록됩니다.'
				]
			},
			{
				question: '비용은 얼마인가요?',
				answer: ['MCP 서버에는 별도 요금이 없으며 모든 플랜에서 쓸 수 있습니다. {pricing}']
			}
		]
	},
	cta: {
		title: '소셜 미디어 운영을 AI에 맡기세요',
		text: 'PostMovo MCP 링크를 어시스턴트에 추가하고 말 한마디로 어디든 게시하세요.',
		primary: '시작하기',
		secondary: '요금제 보기'
	}
};

export default mcp;
