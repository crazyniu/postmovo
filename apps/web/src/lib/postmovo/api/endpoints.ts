// What each page's API drawer lists: the operations behind that page, with a
// request that works once its capital placeholders are filled in.
// endpoints.test.ts holds every entry against the API's own description.
import { m } from '#lib/paraglide/messages.js';

type ExampleValue =
	| string
	| number
	| boolean
	| readonly ExampleValue[]
	| { readonly [field: string]: ExampleValue };

export type EndpointMethod = 'GET' | 'POST' | 'PATCH' | 'DELETE';

export interface Endpoint {
	/** The operation's id, which is also its page in the reference. */
	operation: string;
	/** The folder of the reference it stands in. */
	folder: string;
	method: EndpointMethod;
	path: string;
	title: () => string;
	/** What stands for `{id}` in the example. */
	id?: string;
	/** `WORKSPACE_ID` becomes the workspace the person is in. */
	query?: Readonly<Record<string, string>>;
	body?: { readonly [field: string]: ExampleValue };
}

export type ApiPageID =
	| 'connections'
	| 'posts'
	| 'queues'
	| 'analytics'
	| 'inbox'
	| 'links'
	| 'media'
	| 'webhooks'
	| 'logs'
	| 'keys';

interface ApiPage {
	name: () => string;
	endpoints: readonly Endpoint[];
}

const apiPage = (name: () => string, endpoints: readonly Endpoint[]): ApiPage => ({
	name,
	endpoints
});

const workspace = { workspace_id: 'WORKSPACE_ID' } as const;

const deliveries: Endpoint = {
	operation: 'list-webhook-deliveries',
	folder: 'webhooks',
	method: 'GET',
	path: '/webhooks/deliveries',
	title: m.postmovo_api_do_deliveries,
	query: workspace
};

export const apiPages = {
	connections: apiPage(m.postmovo_nav_connections, [
		{
			operation: 'list-accounts',
			folder: 'accounts',
			method: 'GET',
			path: '/accounts',
			title: m.postmovo_api_do_channels,
			query: workspace
		},
		{
			operation: 'create-connect-link',
			folder: 'connect-links',
			method: 'POST',
			path: '/connect-links',
			title: m.postmovo_api_do_connect_link,
			body: { ...workspace, return_url: 'https://example.com/connected' }
		},
		{
			operation: 'get-connect-link',
			folder: 'connect-links',
			method: 'GET',
			path: '/connect-links/{id}',
			title: m.postmovo_api_do_connect_link_result,
			id: 'CONNECT_LINK_ID',
			query: workspace
		},
		{
			operation: 'get-account-connection',
			folder: 'accounts',
			method: 'GET',
			path: '/accounts/{account_id}/connection',
			title: m.postmovo_api_do_channel_connection
		},
		{
			operation: 'disconnect-account',
			folder: 'accounts',
			method: 'DELETE',
			path: '/accounts/{account_id}',
			title: m.postmovo_api_do_channel_disconnect
		}
	]),
	posts: apiPage(m.common_posts, [
		{
			operation: 'list-publications',
			folder: 'publications',
			method: 'GET',
			path: '/publications',
			title: m.postmovo_api_do_posts,
			query: workspace
		},
		{
			operation: 'create-publication',
			folder: 'publications',
			method: 'POST',
			path: '/publications',
			title: m.common_create_post,
			body: {
				...workspace,
				title: 'Launch day',
				source_text: 'We just launched.',
				content_profile: 'short_text',
				social_account_ids: ['CHANNEL_ID']
			}
		},
		{
			operation: 'get-publication',
			folder: 'publications',
			method: 'GET',
			path: '/publications/{id}',
			title: m.postmovo_api_do_post,
			id: 'POST_ID'
		},
		{
			operation: 'schedule-publication',
			folder: 'publications',
			method: 'POST',
			path: '/publications/{id}/schedule',
			title: m.postmovo_api_do_post_schedule,
			id: 'POST_ID',
			body: { expected_revision: 1 }
		},
		{
			operation: 'queue-publication',
			folder: 'publications',
			method: 'POST',
			path: '/publications/{id}/queue',
			title: m.postmovo_api_do_post_queue,
			id: 'POST_ID',
			body: { expected_revision: 1 }
		},
		{
			operation: 'publish-publication-now',
			folder: 'publications',
			method: 'POST',
			path: '/publications/{id}/publish-now',
			title: m.postmovo_api_do_post_publish,
			id: 'POST_ID',
			body: { expected_revision: 1 }
		},
		{
			operation: 'retry-failed-publication-renditions',
			folder: 'publications',
			method: 'POST',
			path: '/publications/{id}/retry-failed',
			title: m.postmovo_api_do_post_retry,
			id: 'POST_ID'
		},
		{
			operation: 'delete-publication',
			folder: 'publications',
			method: 'DELETE',
			path: '/publications/{id}',
			title: m.postmovo_api_do_post_delete,
			id: 'POST_ID'
		}
	]),
	queues: apiPage(m.postmovo_queues, [
		{
			operation: 'list-posting-schedules',
			folder: 'posting-schedules',
			method: 'GET',
			path: '/posting-schedules',
			title: m.postmovo_api_do_times,
			query: workspace
		},
		{
			operation: 'get-next-available-slot',
			folder: 'posting-schedules',
			method: 'GET',
			path: '/posting-schedules/next-slot',
			title: m.postmovo_api_do_next_time,
			query: { ...workspace, social_account_id: 'CHANNEL_ID' }
		},
		{
			operation: 'pause-channel-queue',
			folder: 'posting-schedules',
			method: 'POST',
			path: '/accounts/{id}/queue/pause',
			title: m.video_editor_queue_pause,
			id: 'CHANNEL_ID'
		},
		{
			operation: 'resume-channel-queue',
			folder: 'posting-schedules',
			method: 'POST',
			path: '/accounts/{id}/queue/resume',
			title: m.video_editor_queue_resume,
			id: 'CHANNEL_ID'
		},
		{
			operation: 'delete-posting-schedule',
			folder: 'posting-schedules',
			method: 'DELETE',
			path: '/posting-schedules/{id}',
			title: m.postmovo_api_do_time_delete,
			id: 'POSTING_TIME_ID'
		}
	]),
	analytics: apiPage(m.common_analytics, [
		{
			operation: 'get-analytics-overview',
			folder: 'analytics',
			method: 'GET',
			path: '/analytics',
			title: m.postmovo_api_do_analytics,
			query: { ...workspace, days: '30' }
		},
		{
			operation: 'get-publication-analytics',
			folder: 'analytics',
			method: 'GET',
			path: '/analytics/publications/{id}',
			title: m.postmovo_api_do_analytics_post,
			id: 'POST_ID',
			query: workspace
		},
		{
			operation: 'get-inbox-analytics',
			folder: 'analytics',
			method: 'GET',
			path: '/analytics/inbox',
			title: m.postmovo_api_do_inbox_numbers,
			query: { ...workspace, days: '30' }
		},
		{
			operation: 'export-analytics',
			folder: 'analytics',
			method: 'GET',
			path: '/analytics/export',
			title: m.postmovo_api_do_analytics_export,
			query: { ...workspace, days: '30', format: 'csv' }
		},
		{
			operation: 'refresh-analytics',
			folder: 'analytics',
			method: 'POST',
			path: '/analytics/refresh',
			title: m.postmovo_api_do_analytics_refresh,
			body: workspace
		}
	]),
	inbox: apiPage(m.common_inbox, [
		{
			operation: 'list-engagement',
			folder: 'engagement',
			method: 'GET',
			path: '/engagement',
			title: m.postmovo_api_do_comments,
			query: { ...workspace, kind: 'comment', unread_only: 'true' }
		},
		{
			operation: 'queue-engagement-action',
			folder: 'engagement',
			method: 'POST',
			path: '/engagement/{item_id}/actions',
			title: m.postmovo_api_do_comment_reply,
			id: 'COMMENT_ID',
			body: { ...workspace, action: 'reply', message: 'Thank you!' }
		},
		{
			operation: 'set-engagement-state',
			folder: 'engagement',
			method: 'POST',
			path: '/engagement/state',
			title: m.postmovo_api_do_comment_answered,
			body: { ...workspace, ids: ['COMMENT_ID'], read: true }
		},
		{
			operation: 'refresh-engagement',
			folder: 'engagement',
			method: 'POST',
			path: '/engagement/refresh',
			title: m.postmovo_api_do_comments_refresh,
			body: workspace
		}
	]),
	links: apiPage(m.compose_ai_context_links, [
		{
			operation: 'list-tracked-links',
			folder: 'workspaces',
			method: 'GET',
			path: '/workspaces/{workspace_id}/links',
			title: m.postmovo_api_do_links
		},
		{
			operation: 'create-tracked-links',
			folder: 'workspaces',
			method: 'POST',
			path: '/workspaces/{workspace_id}/links',
			title: m.postmovo_api_do_link_create,
			body: { request_id: 'launch-1', links: [{ destination: 'https://example.com/launch' }] }
		},
		{
			operation: 'get-link-report',
			folder: 'workspaces',
			method: 'GET',
			path: '/workspaces/{workspace_id}/links/report',
			title: m.postmovo_api_do_link_clicks,
			query: { days: '30' }
		},
		{
			operation: 'get-tracked-link-qr',
			folder: 'workspaces',
			method: 'GET',
			path: '/workspaces/{workspace_id}/links/{id}/qr',
			title: m.postmovo_api_do_link_qr,
			id: 'LINK_ID'
		},
		{
			operation: 'update-tracked-link',
			folder: 'workspaces',
			method: 'PATCH',
			path: '/workspaces/{workspace_id}/links/{id}',
			title: m.postmovo_api_do_link_change,
			id: 'LINK_ID',
			body: { destination: 'https://example.com/new', status: 'active', revision: 1 }
		}
	]),
	media: apiPage(m.postmovo_admin_media_library, [
		{
			operation: 'list-media',
			folder: 'media',
			method: 'GET',
			path: '/media',
			title: m.postmovo_api_do_media,
			query: workspace
		},
		{
			operation: 'create-media-upload-session',
			folder: 'media',
			method: 'POST',
			path: '/media/upload-session',
			title: m.postmovo_api_do_upload,
			body: { ...workspace, filename: 'launch.mp4', mime_type: 'video/mp4', size: 1048576 }
		},
		{
			operation: 'complete-media-upload-session',
			folder: 'media',
			method: 'POST',
			path: '/media/upload-session/{id}/complete',
			title: m.postmovo_api_do_upload_finish,
			id: 'UPLOAD_ID',
			body: workspace
		},
		{
			operation: 'get-media-usage',
			folder: 'media',
			method: 'GET',
			path: '/media/{id}/usage',
			title: m.postmovo_api_do_media_usage,
			id: 'MEDIA_ID'
		},
		{
			operation: 'update-media',
			folder: 'media',
			method: 'PATCH',
			path: '/media/{id}',
			title: m.postmovo_api_do_media_change,
			id: 'MEDIA_ID',
			body: { alt_text: 'The team on launch day' }
		},
		{
			operation: 'delete-media',
			folder: 'media',
			method: 'DELETE',
			path: '/media/{id}',
			title: m.postmovo_api_do_media_trash,
			id: 'MEDIA_ID'
		}
	]),
	webhooks: apiPage(m.postmovo_settings_webhooks, [
		{
			operation: 'list-webhooks',
			folder: 'webhooks',
			method: 'GET',
			path: '/webhooks',
			title: m.postmovo_api_do_webhooks,
			query: workspace
		},
		{
			operation: 'create-webhook',
			folder: 'webhooks',
			method: 'POST',
			path: '/webhooks',
			title: m.postmovo_api_do_webhook_add,
			body: {
				...workspace,
				url: 'https://example.com/hooks/postmovo',
				events: ['post.published', 'post.failed']
			}
		},
		{
			operation: 'update-webhook',
			folder: 'webhooks',
			method: 'PATCH',
			path: '/webhooks/{id}',
			title: m.postmovo_api_do_webhook_change,
			id: 'WEBHOOK_ID',
			body: { ...workspace, events: ['post.failed'] }
		},
		deliveries,
		{
			operation: 'resend-webhook-delivery',
			folder: 'webhooks',
			method: 'POST',
			path: '/webhooks/deliveries/{id}/resend',
			title: m.postmovo_api_do_delivery_resend,
			id: 'DELIVERY_ID',
			body: workspace
		},
		{
			operation: 'delete-webhook',
			folder: 'webhooks',
			method: 'DELETE',
			path: '/webhooks/{id}',
			title: m.postmovo_api_do_webhook_delete,
			id: 'WEBHOOK_ID',
			query: workspace
		}
	]),
	logs: apiPage(m.postmovo_nav_logs, [
		{
			operation: 'list-publication-events',
			folder: 'publications',
			method: 'GET',
			path: '/publications/{id}/events',
			title: m.postmovo_api_do_post_events,
			id: 'POST_ID'
		},
		deliveries,
		{
			operation: 'list-mcp-activity',
			folder: 'mcp',
			method: 'GET',
			path: '/mcp/activity',
			title: m.postmovo_api_do_ai_requests,
			query: workspace
		},
		{
			operation: 'get-api-usage',
			folder: 'auth',
			method: 'GET',
			path: '/api-usage',
			title: m.postmovo_api_do_usage
		}
	]),
	keys: apiPage(m.postmovo_apps_api, [])
} satisfies Record<ApiPageID, ApiPage>;

export const referenceURL = 'https://postmovo.com/docs/api-reference';

export function endpointDocsURL(endpoint: Endpoint): string {
	return `${referenceURL}/${endpoint.folder}/${endpoint.operation}`;
}
