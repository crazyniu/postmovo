// What a post card shows, built on the server because reading time comes from the article body.
import {
	postmovoAuthorFor,
	postmovoNews,
	postmovoPosts,
	type PostmovoNewsItem,
	type PostmovoPost
} from '@openpost/social-images/postmovo-site';
import { listPage } from '../pages';
import { postCategory, postsInTopic, topicPath } from '../site';
import { blogBody, newsBody, readMinutes } from './articles';

export interface PostCardData {
	href: string;
	title: string;
	summary: string;
	date: string;
	cover: string;
	minutes: number;
	// The pen name the post is published under.
	author: { slug: string; name: string };
	// Blog posts carry their category; news items show a plain "News" label.
	topic?: { slug: string; name: string; color: string };
}

export function blogCard(post: PostmovoPost): PostCardData {
	const category = postCategory(post);
	return {
		href: `/blog/${post.slug}`,
		title: post.title,
		summary: post.summary,
		date: post.date,
		cover: post.cover,
		minutes: readMinutes(blogBody(post.slug) ?? []),
		author: postmovoAuthorFor(post),
		topic: category && { slug: category.slug, name: category.name, color: category.color }
	};
}

export function newsCard(item: PostmovoNewsItem): PostCardData {
	return {
		href: `/news/${item.slug}`,
		title: item.title,
		summary: item.summary,
		date: item.date,
		cover: item.cover,
		minutes: readMinutes(newsBody(item.slug) ?? []),
		author: postmovoAuthorFor(item)
	};
}

export const blogCards = () => postmovoPosts.map(blogCard);

// One page of the blog's list or of a topic's.
export function blogList(page: number) {
	const { items, pages } = listPage('/blog', postmovoPosts, page);
	return { cards: items.map(blogCard), pages };
}
export function topicList(slug: string, page: number) {
	const { items, pages } = listPage(topicPath(slug), postsInTopic(slug), page);
	return { cards: items.map(blogCard), pages };
}
export const newsCards = () => postmovoNews.map(newsCard);

// Posts that share the most topics with this one come first; newer posts break ties.
export function relatedBlogCards(post: PostmovoPost, count = 3): PostCardData[] {
	const shared = (other: PostmovoPost) =>
		other.topics.filter((topic) => post.topics.includes(topic)).length;
	return postmovoPosts
		.filter((other) => other.slug !== post.slug)
		.map((other, index) => ({ other, index, score: shared(other) }))
		.sort((a, b) => b.score - a.score || a.index - b.index)
		.slice(0, count)
		.map(({ other }) => blogCard(other));
}
