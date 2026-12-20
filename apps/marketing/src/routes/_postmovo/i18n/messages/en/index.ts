import home from './home';
import pricing from './pricing';
import shell from './shell';

// English is the source: its shape is the type every other language must match.
const en = { home, pricing, shell };

export type Messages = typeof en;
export default en;
