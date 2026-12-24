import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 요금제: 채널 {essentialsChannels}개 월 {price}부터',
		description:
			'Essentials는 채널 {essentialsChannels}개에 월 {essentials}, Team은 {teamChannels}개에 {team}, Agency는 {agencyChannels}개에 {agency}입니다. 처음 {trial}일은 무료이고, 연간 결제 시 {months}개월분을 아낄 수 있습니다.'
	},
	// One sentence other pages quote when they mention the price.
	line: '플랜은 채널 {essentialsChannels}개 기준 월 {price}, 연간 결제 시 연 {yearly}부터입니다. 모든 플랜은 처음 {trial}일 동안 무료입니다.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '모든 채널을 [정액 요금]으로',
		text: '채널 수에 맞는 플랜을 고르세요. 모든 소셜 네트워크, 대기열, AI 에이전트가 모든 플랜에 들어 있고, 처음 {trial}일은 무료입니다.'
	},
	controls: {
		plans: '플랜',
		channels: '채널 {count}개',
		billing: '결제 주기',
		monthly: '월간',
		yearly: '연간',
		save: '{months}개월분 절약'
	},
	plans: {
		recommended: '추천',
		perMonth: '/월',
		billedYearly: '연간 {total} 결제',
		billedMonthly: '매월 결제',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{plan} 플랜: {cta}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'유료 플랜은 곧 열립니다. 그때까지 새 계정은 채널 {free}개까지 무료이고, Team도 카드 없이 {trial}일 동안 체험할 수 있습니다.',
		note: '가입, 채널 연결, 게시물 작성은 무료이며 카드도 필요 없습니다. 플랜은 첫 게시물을 내보낼 때 고르면 됩니다.',
		essentials: {
			name: 'Essentials',
			tagline: '몇 개 채널에 혼자 게시하는 분을 위한 플랜입니다.',
			listLabel: '포함된 기능:',
			features: [
				'채널 {essentialsChannels}개',
				'X를 포함한 모든 네트워크',
				'예약 게시물과 스레드 무제한',
				'X 게시물 월 {essentialsPosts}개',
				'아이디어 무제한',
				'인사이트',
				'커뮤니티 수신함',
				'API, MCP, CLI와 API 키 {essentialsKeys}개',
				'미디어 {essentialsStorage}',
				'사용자 1명'
			],
			cta: '시작하기'
		},
		team: {
			name: 'Team',
			tagline: '함께 기획하고 검토하고 게시하는 팀을 위한 플랜입니다.',
			listLabel: 'Essentials의 모든 기능에 더해:',
			features: [
				'채널 {teamChannels}개',
				'팀원 무제한',
				'멤버별 접근 권한',
				'콘텐츠 승인',
				'여러 워크스페이스',
				'X 게시물 월 {teamPosts}개',
				'API 키 {teamKeys}개와 더 많은 API 요청',
				'미디어 {teamStorage}'
			],
			cta: '시작하기'
		},
		agency: {
			name: 'Agency',
			tagline: '채널이 많은 에이전시와 브랜드를 위한 플랜입니다.',
			listLabel: 'Team의 모든 기능에 더해:',
			features: [
				'채널 {agencyChannels}개',
				'X 게시물 월 {agencyPosts}개',
				'API 키 {agencyKeys}개와 가장 많은 API 요청',
				'미디어 {agencyStorage}'
			],
			cta: '시작하기'
		}
	},
	compare: {
		title: '플랜별 기능 비교',
		lede: '모든 네트워크, AI 에이전트, API, 수신함, 인사이트는 모든 플랜에 포함됩니다. 플랜마다 다른 것은 채널, 사용자, 워크스페이스 수입니다.',
		feature: '기능',
		from: '월 {price}',
		included: '포함',
		notIncluded: '미포함',
		values: {
			unlimited: '무제한',
			several: '여러 개'
		},
		groups: {
			create: {
				name: '제작',
				rows: {
					ideas: '아이디어 보드',
					tags: '태그',
					templates: '게시물 템플릿',
					drafts: '초안'
				}
			},
			publish: {
				name: '게시',
				rows: {
					channels: '채널',
					networks: 'X를 포함한 모든 네트워크',
					posts: '예약 게시물과 스레드',
					xPosts: 'X 월간 게시물 수',
					calendar: '드래그 앤 드롭 캘린더',
					queue: '채널별 대기열과 게시 시간',
					versions: '채널별 게시물 버전',
					firstComment: '첫 댓글 예약',
					shortLinks: '클릭 추적 단축 링크',
					groups: '채널 그룹',
					media: '미디어 저장 공간'
				}
			},
			community: {
				name: '커뮤니티',
				rows: {
					inbox: '수신함 하나에서 댓글에 답하기',
					xReplies: 'X에서 읽어 오는 월간 답글 수',
					savedReplies: '저장된 답글',
					score: '댓글 점수'
				}
			},
			insights: {
				name: '인사이트',
				rows: {
					insights: '채널·게시물 인사이트',
					reports: 'PDF·Markdown 리포트',
					goal: '게시 목표와 연속 기록'
				}
			},
			collaborate: {
				name: '협업',
				rows: {
					users: '사용자',
					access: '멤버별 접근 권한',
					approval: '콘텐츠 승인',
					workspaces: '워크스페이스'
				}
			},
			agents: {
				name: 'AI 에이전트와 개발자',
				rows: {
					mcp: 'Claude, ChatGPT, Cursor 등을 위한 MCP 서버',
					api: 'REST API와 TypeScript SDK',
					apiKeys: '1인당 API 키',
					apiRequests: '월간 API 요청 수(모든 채널 연결 시)',
					cli: 'CLI와 n8n 노드',
					webhooks: '웹훅'
				}
			},
			support: {
				name: '지원',
				rows: {
					email: '이메일 지원'
				}
			}
		}
	},
	faq: {
		title: '자주 묻는 질문',
		items: [
			{
				question: 'PostMovo는 무료인가요?',
				answer: [
					'가입, 채널 연결, 게시물 작성은 무료입니다. 게시도 처음 {trial}일 동안 무료이며, 그 이후 플랜은 채널 {essentialsChannels}개 기준 월 {price}부터입니다.'
				]
			},
			{
				question: '무료 체험이 있나요?',
				answer: [
					'네. 모든 플랜은 처음 {trial}일 동안 무료입니다. 카드는 플랜을 고를 때 등록하지만 그날은 청구되지 않으며, 첫 결제 전에 이메일로 알려 드립니다. 그 전에 해지하면 비용이 들지 않습니다.'
				]
			},
			{
				question: '채널은 어떻게 세나요?',
				answer: [
					'게시하는 계정 하나하나가 채널입니다. YouTube 채널, TikTok 계정, Facebook 페이지가 각각 채널 하나입니다. YouTube 채널이 3개면 3개로 계산합니다.'
				]
			},
			{
				question: '어떤 플랜이 맞을까요?',
				answer: [
					'Essentials는 채널 {essentialsChannels}개까지 혼자 쓰는 분을 위한 플랜입니다. Team은 채널 {teamChannels}개에 팀원 무제한, 멤버별 접근 권한, 콘텐츠 승인, 여러 워크스페이스가 추가됩니다. Agency는 같은 기능을 채널 {agencyChannels}개까지 쓸 수 있습니다.'
				]
			},
			{
				question: '채널이 더 필요하면 어떻게 하나요?',
				answer: [
					'설정에서 언제든지 상위 플랜으로 바꿀 수 있습니다. 남은 기간의 차액만 결제하면 됩니다.'
				]
			},
			{
				question: '나중에 채널을 바꿀 수 있나요?',
				answer: [
					'네. 언제든지 채널 하나를 연결 해제하고 다른 채널을 연결할 수 있습니다. 동시에 연결된 채널만 셉니다.'
				]
			},
			{
				question: '게시물 수에 제한이 있나요?',
				answer: [
					'X에만 있습니다. X는 게시물마다 요금을 받기 때문입니다. X 게시물은 Essentials가 월 {essentialsPosts}개, Team이 {teamPosts}개, Agency가 {agencyPosts}개이며, 체험 중에는 {trialPosts}개입니다. 링크가 있는 게시물은 X 요금이 더 비싸서 {linkPosts}개에 {linkPrice}인 묶음으로 따로 판매합니다.'
				]
			},
			{
				question: 'AI 에이전트도 포함되나요?',
				answer: [
					'네. 모든 플랜에 들어 있습니다. MCP 서버, CLI, API에는 별도 요금이 없어서 Claude, ChatGPT를 비롯한 어떤 에이전트든 대신 예약해 줄 수 있습니다.'
				]
			},
			{
				question: '월간 결제와 연간 결제 중 어느 쪽이 좋을까요?',
				answer: [
					'어느 쪽이든 괜찮습니다. 연간 결제는 {paid}개월분 요금으로 1년을 이용하며, Essentials는 연 {yearly}입니다.'
				]
			},
			{
				question: '판매세와 부가가치세(VAT)는 누가 처리하나요?',
				answer: [
					'결제는 PostMovo의 판매 대행사가 처리하며, 판매세와 부가가치세도 대행사가 맡습니다. 구독은 설정에서 언제든지 해지할 수 있습니다.'
				]
			},
			{
				question: '환불이 되나요?',
				answer: ['네. 환불 조건과 방법은 아래 환불 정책에서 확인할 수 있습니다.']
			}
		]
	},
	refund: '환불 정책 보기'
};

export default pricing;
