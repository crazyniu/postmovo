import type { ChannelsMessages } from './messages/en/channels';
import type { FeaturesMessages } from './messages/en/features';
import type { McpMessages } from './messages/en/mcp';

// The texts of the feature, channel and MCP pages. Only those pages fetch them, each in its own
// language; the English routes import the English files themselves, so the home page never
// downloads them.
const features = import.meta.glob<{ default: FeaturesMessages }>([
	'./messages/*/features.ts',
	'!./messages/en/features.ts'
]);
const channels = import.meta.glob<{ default: ChannelsMessages }>([
	'./messages/*/channels.ts',
	'!./messages/en/channels.ts'
]);
const mcp = import.meta.glob<{ default: McpMessages }>([
	'./messages/*/mcp.ts',
	'!./messages/en/mcp.ts'
]);

/** A translated language's feature pages. English only if the language has none yet. */
export async function loadFeatureTexts(code: string): Promise<FeaturesMessages> {
	const load = features[`./messages/${code}/features.ts`];
	return (await (load ?? (() => import('./messages/en/features')))()).default;
}

/** A translated language's channel pages. English only if the language has none yet. */
export async function loadChannelTexts(code: string): Promise<ChannelsMessages> {
	const load = channels[`./messages/${code}/channels.ts`];
	return (await (load ?? (() => import('./messages/en/channels')))()).default;
}

/** A translated language's MCP page. English only if the language has none yet. */
export async function loadMcpTexts(code: string): Promise<McpMessages> {
	const load = mcp[`./messages/${code}/mcp.ts`];
	return (await (load ?? (() => import('./messages/en/mcp')))()).default;
}
