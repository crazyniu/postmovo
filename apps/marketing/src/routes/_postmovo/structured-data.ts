import brand from '../../../../../config/public-brand.json';
import type { MarketingRouteEntry } from '@openpost/social-images';
import { structuredDataForMarketingPage } from '../_structured-data';
import { docsUrl, pricePerChannel } from './site';

const siteUrl = brand.url;
const websiteId = `${siteUrl}/#website`;
const softwareId = `${siteUrl}/#software`;
const organizationId = `${siteUrl}/#organization`;

// The upstream graph describes OpenPost: its name, plans, source repository and operator. PostMovo
// keeps the page, breadcrumb and article nodes, which come from the route, and states its own facts.
const upstreamProductIds = new Set([
	websiteId,
	softwareId,
	organizationId,
	`${siteUrl}/#source`,
	`${siteUrl}/#operator`
]);

function offer() {
	const price = String(pricePerChannel);
	return {
		'@type': 'Offer',
		name: `${brand.name} channel`,
		description: 'One connected channel, billed monthly, with every feature included.',
		price,
		priceCurrency: 'USD',
		url: `${siteUrl}/pricing`,
		priceSpecification: {
			'@type': 'UnitPriceSpecification',
			price,
			priceCurrency: 'USD',
			unitText: 'MONTH',
			referenceQuantity: { '@type': 'QuantitativeValue', value: 1, unitText: 'channel' }
		}
	};
}

export function structuredDataForPage(entry: MarketingRouteEntry) {
	const upstream = structuredDataForMarketingPage(entry);
	const softwareBase = {
		'@id': softwareId,
		'@type': ['SoftwareApplication', 'WebApplication'],
		name: brand.name,
		url: siteUrl,
		applicationCategory: 'BusinessApplication',
		operatingSystem: 'Web',
		description: brand.shortDescription,
		softwareHelp: { '@type': 'WebPage', url: docsUrl },
		featureList: [
			'Scheduling, a posting queue and publish now',
			'Several accounts per network',
			'Text and media adjusted for each account',
			'Drafts, scheduled, published and failed posts in one place',
			'MCP server for AI assistants',
			'REST API'
		],
		publisher: { '@id': organizationId },
		image: brand.logo
	};
	const software =
		entry.path === '/' || entry.path === '/pricing'
			? { ...softwareBase, offers: offer() }
			: softwareBase;
	return {
		'@context': upstream['@context'],
		'@graph': [
			{
				'@id': websiteId,
				'@type': 'WebSite',
				name: brand.name,
				url: siteUrl,
				description: brand.shortDescription,
				inLanguage: 'en',
				publisher: { '@id': organizationId },
				about: { '@id': softwareId }
			},
			software,
			{
				'@id': organizationId,
				'@type': 'Organization',
				name: brand.name,
				url: brand.url,
				description: brand.shortDescription,
				logo: { '@type': 'ImageObject', url: brand.logo, width: 512, height: 512 },
				email: brand.email,
				contactPoint: {
					'@type': 'ContactPoint',
					contactType: 'customer support',
					email: brand.email,
					url: `${siteUrl}/contact`,
					availableLanguage: ['English']
				}
			},
			...upstream['@graph'].filter((node) => !upstreamProductIds.has(node['@id']))
		]
	};
}
