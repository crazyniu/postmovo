// PostMovo fork: the media picker's sources beyond upload and the library,
// each tied to the admin-only area that owns its backend. Until visibility
// loads nothing extra is offered, so a hidden tool never flashes into view.
export type MediaSources = {
	camera: boolean;
	stock: boolean;
	meme: boolean;
};

export function mediaSources(hidden: readonly string[] | null | undefined): MediaSources {
	if (!hidden) return { camera: false, stock: false, meme: false };
	const creative = !hidden.includes('creative_tools');
	return {
		camera: creative,
		stock: !hidden.includes('stock_media'),
		meme: creative
	};
}
