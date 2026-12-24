// PostMovo fork: the languages a post or its captions can be marked with, by
// name, so that nobody has to know a language code.

// Every living language with a two-letter code. The networks accept them all.
const codes =
	'aa ab af ak am an ar as av ay az ba be bg bi bm bn bo br bs ca ce ch co cr cs cv cy da de dv dz ' +
	'ee el en eo es et eu fa ff fi fj fo fr fy ga gd gl gn gu gv ha he hi ho hr ht hu hy hz id ig ii ' +
	'ik is it iu ja jv ka kg ki kj kk kl km kn ko kr ks ku kv kw ky la lb lg li ln lo lt lu lv mg mh ' +
	'mi mk ml mn mr ms mt my na nb nd ne ng nl nn no nr nv ny oc oj om or os pa pl ps pt qu rm rn ro ' +
	'ru rw sa sc sd se sg si sk sl sm sn so sq sr ss st su sv sw ta te tg th ti tk tl tn to tr ts tt ' +
	'ty ug uk ur uz ve vi wa wo xh yi yo za zh zu';

// Where a network tells written forms of one language apart, it has its own codes for them.
const written = new Map([
	['mastodon', ['zh-CN', 'zh-HK', 'zh-TW']],
	['peertube', ['zh-Hans', 'zh-Hant', 'pt-BR']],
	['youtube', ['zh-Hans', 'zh-Hant', 'pt-BR']]
]);

export interface LanguageOption {
	value: string;
	label: string;
}

function nameIn(reader: string) {
	const names = new Intl.DisplayNames([reader], { type: 'language', fallback: 'none' });
	return (code: string): string => {
		let name: string | undefined;
		try {
			name = names.of(code);
		} catch {
			// Not a language code: someone wrote it by hand or through the API.
		}
		return name ? name.charAt(0).toLocaleUpperCase(reader) + name.slice(1) : '';
	};
}

/** The reader's language as this list writes it: zh-TW is zh-TW, zh-Hant or zh. */
function readersCode(reader: string, offered: ReadonlySet<string>): string | undefined {
	const { language, script, region } = new Intl.Locale(reader).maximize();
	return [reader, `${language}-${region}`, `${language}-${script}`, language].find((code) =>
		offered.has(code)
	);
}

/** The languages of a network by name in the reader's language, which comes first itself. */
export function postLanguages(
	platform: string,
	reader: string,
	chosen: readonly string[] = []
): LanguageOption[] {
	const variants = written.get(platform) ?? [];
	const nameOf = nameIn(reader);
	const labels = new Map<string, string>();
	const taken = new Set<string>();
	for (const code of [...variants, ...codes.split(' ')]) {
		// One entry per name: Chinese is offered by its written forms where a network has them.
		if (code === 'zh' && variants.some((variant) => variant.startsWith('zh-'))) continue;
		const label = nameOf(code);
		if (!label || taken.has(label)) continue;
		taken.add(label);
		labels.set(code, label);
	}
	const own = readersCode(reader, new Set(labels.keys()));
	for (const code of chosen) {
		if (!labels.has(code)) labels.set(code, nameOf(code) || code);
	}
	const collator = new Intl.Collator(reader);
	return [...labels]
		.map(([value, label]) => ({ value, label }))
		.toSorted(
			(a, b) =>
				Number(b.value === own) - Number(a.value === own) || collator.compare(a.label, b.label)
		);
}
