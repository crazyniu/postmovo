import { BUILT_IN_STYLES } from '@openpost/ui/themes/index';

// PostMovo fork: the built-in styles people can pick. Dithered stays in the
// engine (old references still resolve) but is no longer offered; migration
// 9014 moved saved Dithered choices to Flat.
const retiredStyles = new Set<string>(['dither']);

export const PICKABLE_STYLES = BUILT_IN_STYLES.filter((style) => !retiredStyles.has(style.id));
