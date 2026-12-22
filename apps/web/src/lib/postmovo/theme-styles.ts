import { BUILT_IN_STYLES, type BuiltInColor } from '@openpost/ui/themes/index';
import { m } from '#lib/paraglide/messages.js';

// PostMovo fork: the built-in styles people can pick. Dithered stays in the
// engine (old references still resolve) but is no longer offered; migration
// 9014 moved saved Dithered choices to Flat.
const retiredStyles = new Set<string>(['dither']);

export const PICKABLE_STYLES = BUILT_IN_STYLES.filter((style) => !retiredStyles.has(style.id));

/** The style's name in the interface language; a name of its own, such as PostMovo, stays. */
export function themeStyleLabel(
	style: Pick<(typeof BUILT_IN_STYLES)[number], 'id' | 'name'>
): string {
	switch (style.id) {
		case 'flat':
			return m.theme_value_flat();
		case 'soft':
			return m.postmovo_theme_soft();
		case 'sharp':
			return m.postmovo_theme_sharp();
		case 'editorial':
			return m.theme_value_editorial();
		default:
			return style.name;
	}
}

/** The colour's name in the interface language. */
export function themeColorLabel(color: Pick<BuiltInColor, 'id' | 'name'>): string {
	switch (color.id) {
		case 'orange':
			return m.postmovo_theme_orange();
		case 'green':
			return m.video_editor_curves_green();
		case 'blue':
			return m.video_editor_curves_blue();
		case 'violet':
			return m.postmovo_tags_color_violet();
		case 'rose':
			return m.postmovo_theme_rose();
		case 'graphite':
			return m.postmovo_theme_graphite();
		case 'techblue':
			return m.postmovo_theme_techblue();
		default:
			return color.name;
	}
}
