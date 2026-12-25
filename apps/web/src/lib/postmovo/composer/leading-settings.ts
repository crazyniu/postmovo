// The fields most posts need on a network, in the order an author fills them
// in. The others wait under "More options".
const leading = {
	instagram: [
		'is_trial_reel',
		'collaborators',
		'user_tags',
		'first_comment',
		'cover_media_id',
		'is_ai_generated'
	],
	facebook: ['video_title', 'first_comment'],
	tiktok: [
		'photo_title',
		'content_posting_method',
		'privacy_level',
		'comment',
		'duet',
		'stitch',
		'commercial_content',
		'brand_organic_toggle',
		'brand_content_toggle',
		'auto_add_music',
		'cover_timestamp_ms',
		'is_aigc'
	],
	youtube: [
		'title',
		'category_id',
		'privacy',
		'tags',
		'thumbnail_media_id',
		'first_comment',
		'self_declared_made_for_kids',
		'contains_synthetic_media'
	],
	linkedin: ['first_comment', 'visibility'],
	x: ['reply_settings', 'made_with_ai', 'paid_partnership'],
	threads: ['topic_tag', 'reply_control', 'spoiler', 'ghost_post'],
	bluesky: ['reply_gate', 'languages', 'self_labels'],
	mastodon: ['visibility', 'sensitive', 'spoiler_text'],
	pixelfed: ['visibility', 'sensitive', 'spoiler_text'],
	pinterest: ['board_id', 'pin_title', 'destination_link', 'cover_media_id', 'is_ai_generated'],
	googlebusiness: [
		'location_id',
		'topic_type',
		'event_title',
		'event_start_date',
		'event_start_time',
		'event_end_date',
		'event_end_time',
		'offer_coupon_code',
		'offer_redeem_url',
		'offer_terms',
		'call_to_action',
		'action_url'
	],
	discord: ['channel_id', 'tts', 'crosspost'],
	peertube: ['title', 'category', 'privacy', 'tags', 'comments_policy'],
	lemmy: ['community', 'title', 'url', 'nsfw'],
	piefed: ['community', 'title', 'url', 'nsfw'],
	wordpress: ['title', 'status', 'category', 'tags', 'featured_image'],
	devto: ['title', 'status', 'tags', 'cover_url'],
	tumblr: ['blog', 'title', 'tags', 'status']
} satisfies Record<string, string[]>;

export function leadingSettings(network: string): readonly string[] | undefined {
	return Object.entries(leading).find(([name]) => name === network)?.[1];
}
