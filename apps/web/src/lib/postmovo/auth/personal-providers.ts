import type { OIDCProvider } from '#lib/api/client.ts';

const order = ['google', 'apple'];

/**
 * The accounts a person signs in with, in the order both pages show them. A
 * company's own provider is not one of them.
 */
export function personalProviders(providers: readonly OIDCProvider[]): OIDCProvider[] {
	return providers
		.filter((provider) => order.includes(provider.id))
		.toSorted((a, b) => order.indexOf(a.id) - order.indexOf(b.id));
}
