export type LegalPolicyDocument = Readonly<{
  version: string;
  effective_date: string;
  url: string;
  requires_acceptance: boolean;
}>;

export declare const legalPolicy: Readonly<{
  schema_version: 1;
  terms: LegalPolicyDocument;
  privacy: LegalPolicyDocument;
  refunds: LegalPolicyDocument;
}>;

export declare function formatPolicyEffectiveDate(
  policy: LegalPolicyDocument,
  locale?: string,
): string;
