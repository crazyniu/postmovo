import type en from '../en/pages';

// Browser-tab and search-result texts for the feature and channel pages, and the words for what
// each channel publishes. `{count}`, `{name}`, `{trial}`, `{formats}` and `{formatsText}` are filled
// in by the page; keep them as they are. No particle may follow `{name}`, `{formats}` or
// `{formatsText}` directly: put a noun after them ("{name} 채널은", "{formatsText} 예약을").
// Format names follow each network's Korean app: 릴스, 스토리, 핀 are localized, Shorts is not.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: '홈',
	features: {
		publish: {
			title: '소셜 미디어 캘린더와 예약 게시 도구 - PostMovo',
			description:
				'드래그 앤 드롭 캘린더로 한 주 게시물을 계획하고, 채널마다 대기열과 게시 시간을 정해 모든 SNS에 한곳에서 게시하세요.'
		},
		create: {
			title: '소셜 미디어 콘텐츠 아이디어 보드 - PostMovo',
			description:
				'게시물 아이디어를 보드에 저장하고, 태그를 붙이고, 템플릿을 다시 쓰세요. 준비되면 가장 좋은 아이디어를 채널별 버전으로 만들 수 있습니다.'
		},
		community: {
			title: '댓글 관리를 위한 소셜 미디어 수신함 - PostMovo',
			description:
				'여러 채널의 댓글을 수신함 하나에서 읽고 답하세요. 매주 받는 질문에는 저장된 답글을 쓰면 어떤 질문도 며칠씩 기다리지 않습니다.'
		},
		insights: {
			title: '소셜 미디어 분석과 리포트 - PostMovo',
			description:
				'채널의 조회수, 참여도, 팔로워, 시청 시간을 확인하고, 게시물을 정렬해 반응이 좋았던 것을 찾고, PDF나 Markdown 리포트로 내보내세요.'
		},
		collaborate: {
			title: '소셜 미디어 협업과 게시물 승인 - PostMovo',
			description:
				'팀을 초대해 누가 작성하고 누가 승인할지 정하고, 공유 워크스페이스 하나에서 모든 게시물을 나가기 전에 검토하세요.'
		}
	},
	featuresIndex: {
		title: 'SNS 관리 툴의 모든 기능 - PostMovo',
		description:
			'PostMovo의 모든 기능: 콘텐츠 캘린더, 아이디어 보드, 댓글 수신함, 분석과 리포트, 승인 절차, AI 에이전트, API.'
	},
	// The page that lists every channel.
	channels: {
		title: '여러 SNS에 한 번에 업로드: {count}개 지원 - PostMovo',
		description:
			'게시물을 한 번 쓰고 SNS마다 다듬어 YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram 등에 한 번에 예약하세요.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'AI 에이전트용 소셜 미디어 MCP 서버 - PostMovo',
		description:
			'PostMovo MCP 서버로 Claude, ChatGPT, Cursor, Codex 등 모든 MCP 클라이언트에서 게시물을 예약하고 게시하세요. URL 하나로 로그인, API 키 불필요.'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: '{name} 예약 게시 도구: {formats} - PostMovo',
		titleShort: '{name} 예약 게시 도구, {trial}일 무료 - PostMovo',
		description:
			'{name} {formatsText} 예약을 캘린더 하나에서 관리하고 초안은 AI 에이전트에 맡기세요. 처음 {trial}일은 무료입니다.',
		descriptionWithInsights:
			'{name} {formatsText} 예약을 캘린더 하나에서 관리하고, 초안은 AI 에이전트에 맡기고, 성과도 확인하세요. {trial}일 동안 무료입니다.'
	},
	// What each channel publishes. Korean needs no separate sentence form, so `title` and `text`
	// are the same words. Three or more items are joined with commas, two with 과/와.
	formats: {
		facebook: { title: '게시물, 릴스, 스토리', text: '게시물, 릴스, 스토리' },
		instagram: {
			title: '게시물, 릴스, 캐러셀, 스토리',
			text: '게시물, 릴스, 캐러셀, 스토리'
		},
		threads: { title: '게시물, 스레드, 캐러셀', text: '게시물, 스레드, 캐러셀' },
		linkedin: { title: '게시물, 문서, 설문조사', text: '게시물, 문서, 설문조사' },
		bluesky: { title: '게시물, 스레드, 동영상', text: '게시물, 스레드, 동영상' },
		x: { title: '게시물, 스레드, 투표', text: '게시물, 스레드, 투표' },
		tiktok: { title: '동영상과 사진 캐러셀', text: '동영상과 사진 캐러셀' },
		youtube: { title: '동영상과 Shorts', text: '동영상과 Shorts' },
		googlebusiness: { title: '최신 소식, 혜택, 이벤트', text: '최신 소식, 혜택, 이벤트' },
		pinterest: { title: '핀과 동영상 핀', text: '핀과 동영상 핀' },
		mastodon: { title: '게시물과 스레드', text: '게시물과 스레드' },
		discord: { title: '채널 공지', text: '채널 공지' },
		telegram: { title: '채널 게시물', text: '채널 게시물' },
		slack: { title: '채널 메시지', text: '채널 메시지' },
		tumblr: { title: '텍스트, 사진, 동영상', text: '텍스트, 사진, 동영상' },
		wordpress: { title: '블로그 글', text: '블로그 글' },
		devto: { title: '아티클', text: '아티클' },
		nostr: { title: '노트와 사진', text: '노트와 사진' },
		twitch: { title: '채팅 메시지', text: '채팅 메시지' },
		kick: { title: '채팅 메시지', text: '채팅 메시지' },
		dribbble: { title: '샷', text: '샷' },
		whop: { title: '포럼 게시물', text: '포럼 게시물' },
		listmonk: { title: '이메일 뉴스레터', text: '이메일 뉴스레터' },
		pixelfed: { title: '사진과 앨범', text: '사진과 앨범' },
		peertube: { title: '동영상', text: '동영상' },
		lemmy: { title: '토론, 링크, 이미지', text: '토론, 링크, 이미지' },
		piefed: { title: '토론, 링크, 이미지', text: '토론, 링크, 이미지' }
	}
};

export default pages;
