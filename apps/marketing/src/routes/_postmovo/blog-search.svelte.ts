// The blog search text, shared by the box in the blog bar and the post list it filters.
// It lives outside the address so that typing filters at once, without a navigation.
export const blogSearch = $state({ query: '' });
