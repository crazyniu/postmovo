import type { User } from '#lib/api/client.ts';

export const userProfileDefaults = {
	avatar_url: '',
	composer_experience: 'specialized',
	display_name: 'Test user',
	password_usable: true
} satisfies Pick<User, 'avatar_url' | 'composer_experience' | 'display_name' | 'password_usable'>;
