-- +goose Up
CREATE SCHEMA IF NOT EXISTS payment;

CREATE TABLE
    payment.payment_profiles (
        user_id UUID PRIMARY KEY REFERENCES auth.users (id),
        provider_customer_id VARCHAR(100),
        provider_payment_method_id VARCHAR(100),
        created_at TIMESTAMPTZ NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL
    );

COMMENT ON TABLE payment.payment_profiles IS 'The customer at the payment provider, one row per user and shared by every tenant: who they are there and the single card they saved. Kept out of auth.users so a payment change never rewrites the row the sign-in reads.';

COMMENT ON COLUMN payment.payment_profiles.provider_customer_id IS 'The customer at the provider (Stripe cus_...), created on the first card setup.';

COMMENT ON COLUMN payment.payment_profiles.provider_payment_method_id IS 'The saved card at the provider (Stripe pm_...), prepared for charges without the customer. A new card replaces it.';

-- +goose Down
DROP TABLE IF EXISTS payment.payment_profiles;

DROP SCHEMA IF EXISTS payment;
