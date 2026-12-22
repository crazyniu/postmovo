// PostMovo fork: customer reviews for the sign-in pages, shown like Postiz's.
//
// Only real ones: a person who used PostMovo, in their own words, who agreed to
// have the quote, name and photo shown here. Say so in the role when the person
// works on PostMovo. Quotes stay in the language they were written in.

export type AuthReview = {
	name: string;
	/** Job title, or what the person does. */
	role: string;
	quote: string;
	/** Path of a square photo under `static/`. Without one the initial is shown. */
	picture?: string;
};

export const authReviews: AuthReview[] = [];

/**
 * Deals reviews across the columns, then tops each column up with channel cards
 * so it stays tall enough to scroll. A column full of reviews has none left.
 */
export function fillColumns<C>(
	reviews: readonly AuthReview[],
	channelColumns: readonly (readonly C[])[]
): { reviews: AuthReview[]; channels: C[] }[] {
	return channelColumns.map((channels, index) => {
		const own = reviews.filter((_, position) => position % channelColumns.length === index);
		return { reviews: own, channels: channels.slice(0, Math.max(0, channels.length - own.length)) };
	});
}
