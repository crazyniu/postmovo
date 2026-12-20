-- PostMovo: an organization's plan, as Buffer's. No row is the Free plan with
-- the trial unclaimed. The 14-day Team trial is claimed once by the customer;
-- while it runs it outranks the stored plan. "channels" is how many channels a
-- paid plan pays for.
CREATE TABLE organization_plans (
    organization_id text PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    plan text NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'essentials', 'team')),
    channels integer NOT NULL DEFAULT 0 CHECK (channels >= 0),
    billing_cycle text NOT NULL DEFAULT 'monthly' CHECK (billing_cycle IN ('monthly', 'yearly')),
    trial_started_at timestamp with time zone,
    trial_ends_at timestamp with time zone,
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
