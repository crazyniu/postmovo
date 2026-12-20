-- PostMovo: Refer a Friend, as Buffer's page without a reward. A person has
-- one referral code, made the first time they open the page. A new account
-- that signed up through someone's link is recorded once, under the person
-- whose link it was.
CREATE TABLE referral_codes (
    user_id text PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    code text NOT NULL UNIQUE,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE TABLE referrals (
    referred_user_id text PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    referrer_user_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX referrals_referrer_idx ON referrals (referrer_user_id);
