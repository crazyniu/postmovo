type AvatarUploadJSONValue =
	| string
	| number
	| boolean
	| null
	| AvatarUploadJSONValue[]
	| { [key: string]: AvatarUploadJSONValue };

export interface AvatarUploadResponse {
	avatar_url?: string;
}

function responseFields(source: string): Map<string, AvatarUploadJSONValue> {
	const value: AvatarUploadJSONValue = JSON.parse(source);
	if (value === null || Array.isArray(value) || !(value instanceof Object)) return new Map();
	return new Map(Object.entries(value));
}

function responseString(value: AvatarUploadJSONValue | undefined): string | undefined {
	return String(value) === value ? String(value) : undefined;
}

export function parseAvatarUploadResponse(source: string): AvatarUploadResponse {
	const avatarURL = responseString(responseFields(source).get('avatar_url'))?.trim();
	return avatarURL ? { avatar_url: avatarURL } : {};
}

/** The server's own explanation of a refused upload; empty when it gave none. */
export function parseAvatarUploadErrorDetail(source: string): string {
	try {
		const fields = responseFields(source);
		return (
			responseString(fields.get('detail')) ??
			responseString(fields.get('error')) ??
			''
		).trim();
	} catch {
		// A proxy may answer with an HTML page.
		return '';
	}
}
