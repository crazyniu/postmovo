import manifest from "./manifest.json" with { type: "json" };

export const legalPolicy = Object.freeze(manifest);

export function formatPolicyEffectiveDate(policy, locale = "en-GB") {
  const date = new Date(`${policy.effective_date}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) {
    throw new Error(`invalid legal date ${policy.effective_date}`);
  }
  return new Intl.DateTimeFormat(locale, {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(date);
}
