import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`): keep them as they are. Prices arrive with their currency sign ("$5"), so
// never type a number or a sign next to one. Essentials and Team stay in English; the free plan
// is 무료 플랜 in running text.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 요금제: 채널 {free}개까지 무료, 이후 채널당 월 {price}',
		description:
			'PostMovo는 채널 {free}개까지 무료입니다. 이후 Essentials는 채널당 월 {essentials}, Team은 월 {team}이며, 연간 결제 시 {months}개월분을 아낄 수 있습니다.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo는 채널 {free}개까지 무료입니다. 유료 플랜은 채널당 월 {price}부터이며, 연간 결제 시 월 {yearly}부터입니다.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '채널 수에 맞춘 [요금제]',
		text: '채널 {free}개까지는 무료로 시작하세요. 그 이상은 연결한 채널 수만큼 결제하며, 채널이 늘수록 추가 채널의 요금은 더 저렴해집니다.'
	},
	controls: {
		plans: '플랜',
		channelCount: '채널 수',
		fewer: '채널 줄이기',
		more: '채널 늘리기',
		oneChannel: '채널 1개',
		channels: '채널 {count}개',
		billing: '결제 주기',
		monthly: '월간',
		yearly: '연간',
		save: '{months}개월분 절약'
	},
	plans: {
		recommended: '추천',
		freeSub: '최대 {free}개 채널',
		perMonth: '/월',
		billedYearly: '연간 {total} 결제',
		billedMonthly: '매월 결제',
		// Read by screen readers on each card's button: "Team 플랜: 시작하기".
		ctaLabel: '{plan} 플랜: {cta}',
		note: '모든 계정은 무료 플랜으로 시작합니다. Team은 카드 없이 {trial}일 동안 무료로 체험할 수 있습니다. 채널이 더 필요하거나 팀과 함께 쓰고 싶을 때 앱에서 업그레이드하세요.',
		free: {
			name: '무료',
			tagline: '이제 막 시작해 관심 있는 채널을 모두 써 보려는 분을 위한 플랜입니다.',
			listLabel: '포함된 기능:',
			features: [
				'최대 {free}개 채널(X 제외)',
				'캘린더와 대기열로 예약',
				'채널당 예약 게시물 {posts}개',
				'예약 스레드 1개',
				'아이디어 {ideas}개, 태그와 템플릿',
				'커뮤니티 수신함',
				'인사이트',
				'MCP로 연결하는 AI 에이전트',
				'REST API, CLI, SDK(API 키 1개)',
				'사용자 1명'
			],
			cta: '무료로 시작하기'
		},
		essentials: {
			name: 'Essentials',
			tagline: '더 많은 채널에 게시하는 크리에이터와 비즈니스를 위한 플랜입니다.',
			listLabel: '무료 플랜의 모든 기능에 더해:',
			features: [
				'결제한 수만큼 채널 연결',
				'X 채널',
				'예약 게시물, 스레드, 아이디어 무제한',
				'채널 그룹',
				'사용자 1명',
				'API 키 {essentialsKeys}개와 더 많은 API 요청'
			],
			cta: '시작하기'
		},
		team: {
			name: 'Team',
			tagline: '함께 기획하고 검토하고 게시하는 팀과 에이전시를 위한 플랜입니다.',
			listLabel: 'Essentials의 모든 기능에 더해:',
			features: [
				'팀원 무제한',
				'멤버별 접근 권한',
				'콘텐츠 승인',
				'여러 워크스페이스',
				'API 키 {teamKeys}개와 가장 많은 API 요청'
			],
			cta: '시작하기'
		}
	},
	volume: {
		title: '채널을 추가할수록 더 저렴해집니다',
		text: '처음 연결하는 채널에는 기본 요금이 적용됩니다. 채널이 {first}개를 넘으면 추가하는 채널마다 요금이 낮아져, 채널이 늘수록 채널당 평균 요금이 내려갑니다. 요금은 월간 결제 기준 채널당 월 금액이며, 연간 결제 시 {months}개월분이 할인됩니다.',
		channels: '채널',
		each: '채널당 {price}'
	},
	compare: {
		title: '플랜별 기능 비교',
		lede: 'AI 에이전트, API, 수신함, 인사이트는 모든 플랜에 포함됩니다. 유료 플랜에서는 더 많은 채널, 추가 게시 기능, 팀 협업을 쓸 수 있습니다.',
		feature: '기능',
		from: '채널당 월 {price}',
		included: '포함',
		notIncluded: '미포함',
		values: {
			upTo: '최대 {free}개',
			perChannel: '채널당 결제',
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
					xChannels: 'X 채널',
					posts: '채널당 예약 게시물',
					threads: '예약 스레드',
					calendar: '드래그 앤 드롭 캘린더',
					queue: '채널별 대기열과 게시 시간',
					versions: '채널별 게시물 버전',
					firstComment: '첫 댓글 예약',
					shortLinks: '클릭 추적 단축 링크',
					groups: '채널 그룹',
					media: '미디어 라이브러리'
				}
			},
			community: {
				name: '커뮤니티',
				rows: {
					inbox: '수신함 하나에서 댓글에 답하기',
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
					apiRequests: '채널당 월간 API 요청 수(채널 10개까지 합산)',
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
					'네. 무료 플랜에서는 채널을 {free}개까지 연결하고 비용 없이 게시물을 예약할 수 있습니다. 유료 플랜은 채널당 월 {price}부터이며, 연간 결제 시 월 {yearly}부터입니다.'
				]
			},
			{
				question: '무료 체험이 있나요?',
				answer: [
					'네. 모든 계정은 앱 안에서 카드 등록 없이 Team 플랜 {trial}일 체험을 한 번 시작할 수 있습니다. 체험이 끝나면 무료 플랜으로 돌아갑니다. 채널 연결은 그대로 유지되고, 처음 {free}개를 넘는 채널은 업그레이드할 때까지 잠깁니다.'
				]
			},
			{
				question: '채널은 어떻게 세나요?',
				answer: [
					'게시하는 계정 하나하나가 채널입니다. YouTube 채널, TikTok 계정, Facebook 페이지가 각각 채널 하나입니다. YouTube 채널이 3개면 3개로 계산합니다.'
				]
			},
			{
				question: '채널이 늘어나면 요금은 어떻게 달라지나요?',
				answer: [
					'처음 {first}개 채널에는 기본 요금이 적용되고, 그 이후에 추가하는 채널은 더 저렴합니다. 이 페이지의 표에서 채널 수 구간별 요금을 확인할 수 있습니다.'
				]
			},
			{
				question: '월간 결제와 연간 결제 중 어느 쪽이 좋을까요?',
				answer: [
					'어느 쪽이든 괜찮습니다. 연간 결제는 {paid}개월분 요금으로 1년을 이용합니다. Essentials 채널 하나가 월 {price} 대신 월 {yearly}인 셈입니다.'
				]
			},
			{
				question: 'Essentials와 Team은 무엇이 다른가요?',
				answer: [
					'Essentials는 한 사람을 위한 플랜입니다. Team에는 팀원 무제한, 멤버별 접근 권한, 콘텐츠 승인, 여러 워크스페이스가 추가됩니다.'
				]
			},
			{
				question: '나중에 채널을 추가하거나 뺄 수 있나요?',
				answer: [
					'네. 플랜의 채널 수는 언제든지 늘리거나 줄일 수 있고, 요금은 그 수에 따라 달라집니다.'
				]
			},
			{
				question: 'AI 에이전트도 포함되나요?',
				answer: [
					'네. 무료 플랜을 포함한 모든 플랜에 들어 있습니다. MCP 서버, CLI, API에는 별도 요금이 없어서 Claude, ChatGPT를 비롯한 어떤 에이전트든 대신 예약해 줄 수 있습니다.'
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
