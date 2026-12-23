// Where the law asks for a yes before analytics cookies: the EEA, the United Kingdom, Switzerland.
const consentCountries = new Set(
  "AT BE BG CH CY CZ DE DK EE ES FI FR GB GR HR HU IE IS IT LI LT LU LV MT NL NO PL PT RO SE SI SK".split(
    " ",
  ),
);

export function consentNeeded(country: string | undefined): boolean {
  // Cloudflare answers XX for an unknown place and T1 for Tor: ask there as well.
  if (!country || !/^[A-Z]{2}$/u.test(country) || country === "XX") return true;
  return consentCountries.has(country);
}

/**
 * The visitor's country from Cloudflare, which already knows it from the connection. Anything
 * else, such as a self-hosted copy without Cloudflare, counts as unknown and asks for consent.
 */
export async function visitorNeedsConsent(
  request: (url: string, init: RequestInit) => Promise<Response> = (url, init) => fetch(url, init),
): Promise<boolean> {
  try {
    const response = await request("/cdn-cgi/trace", { signal: AbortSignal.timeout(3000) });
    if (!response.ok) return true;
    return consentNeeded(/^loc=(\w+)$/mu.exec(await response.text())?.[1]);
  } catch {
    return true;
  }
}
