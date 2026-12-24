import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{trial}` and `{year}` are filled in by the page.
// Section words used in all three files: Publish 게시, Create 제작, Community 커뮤니티,
// Insights 인사이트, Collaborate 협업. Pricing as a page name is 요금제, a plan is 플랜.
const shell: typeof en = {
	skipToContent: '본문으로 건너뛰기',
	// The button says the current language by its own name; this names the control for screen readers.
	language: '언어',
	nav: {
		home: 'PostMovo 홈',
		primary: '주요 메뉴',
		openMenu: '메뉴 열기',
		closeMenu: '메뉴 닫기',
		login: '로그인',
		// `{price}` is read as "…달러", so the particle is 로.
		signup: '{price}로 시작하기',
		pricing: '요금제',
		menus: {
			features: '기능',
			integrations: '연동',
			resources: '리소스'
		},
		features: {
			publish: {
				title: '게시',
				text: '드래그 앤 드롭 캘린더로 게시물 계획과 예약'
			},
			create: {
				title: '제작',
				text: '보드에 아이디어를 모아 게시물로 만들기'
			},
			community: {
				title: '커뮤니티',
				text: '여러 채널의 댓글에 수신함 하나에서 답하기'
			},
			insights: {
				title: '인사이트',
				text: '성과가 가장 좋은 게시물과 채널 확인'
			},
			collaborate: {
				title: '협업',
				text: '팀을 초대하고 게시 전에 게시물 승인'
			},
			agents: {
				title: 'AI 에이전트',
				text: 'Claude, ChatGPT, Cursor에 예약 맡기기'
			},
			mcp: {
				title: 'MCP 서버',
				text: 'URL 하나로 모든 MCP 클라이언트 연결'
			}
		},
		allFeatures: '모든 기능 보기',
		integrations: {
			channels: '채널',
			allChannels: '모든 채널 보기',
			agents: 'AI 에이전트',
			allAgents: '모든 AI 에이전트 보기',
			developers: '개발자'
		},
		resources: {
			blog: {
				title: '블로그',
				text: '예약, AI 에이전트, 성장에 관한 가이드'
			},
			news: {
				title: '소식',
				text: '새로 나온 채널과 기능 소식'
			},
			docs: {
				title: '개발자 문서',
				text: 'PostMovo를 에이전트, 스크립트, 앱에 연결하기'
			},
			mcpSetup: {
				title: 'MCP 설정',
				text: 'AI 클라이언트별 단계별 가이드'
			},
			support: {
				title: '고객 지원',
				text: '계정, 결제, 채널 요청 문의'
			}
		}
	},
	footer: {
		ready: {
			title: '시작할 준비가 되셨나요?',
			// Each entry is one line.
			lines: [
				'PostMovo로 소셜 미디어 영향력을 키우세요.',
				'예약하고, 분석하고, 팔로워와 소통하세요.'
			]
		},
		tagline: '창업자와 작은 팀을 위한 에이전트 기반 소셜 미디어 예약 게시 도구.',
		columns: {
			features: '기능',
			channels: '채널',
			agents: 'AI 에이전트',
			resources: '리소스',
			company: '회사'
		},
		links: {
			blog: '블로그',
			news: '소식',
			docs: '문서',
			n8n: 'n8n 노드',
			sdk: 'TypeScript SDK',
			pricing: '요금제',
			contact: '문의하기',
			terms: '이용약관',
			privacy: '개인정보 처리방침',
			refunds: '환불 정책',
			dataDeletion: '데이터 삭제'
		},
		// Korean sites keep this line in English.
		rights: '© {year} PostMovo. All rights reserved.'
	},
	cta: {
		title: '시작할 준비가 되셨나요?',
		text: '채널을 연결하고 몇 분 만에 첫 게시물을 예약하세요. 처음 {trial}일은 무료입니다.',
		button: '{price}로 시작하기'
	}
};

export default shell;
