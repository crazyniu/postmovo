function normalizeMediaPath(path: string): string {
	if (!path) return path;
	if (path.startsWith('http://') || path.startsWith('https://')) {
		return path;
	}
	return path.startsWith('/') ? path : `/${path}`;
}

export function getAuthenticatedMediaURL(path: string): string {
	return normalizeMediaPath(path);
}

export function getAuthenticatedMediaByID(mediaID: string): string {
	return getAuthenticatedMediaURL(`/media/${mediaID}`);
}
