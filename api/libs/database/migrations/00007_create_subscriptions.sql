-- +goose Up
CREATE SCHEMA IF NOT EXISTS SUBSCRIPTION;

CREATE TABLE
    SUBSCRIPTION.subscriptions (
        id UUID PRIMARY KEY,
        tenant_id UUID NOT NULL REFERENCES iam.tenants (id),
        user_id UUID NOT NULL REFERENCES auth.users (id),
        items JSONB NOT NULL DEFAULT '[]',
        delivery_weekdays_mask SMALLINT NOT NULL DEFAULT 0,
        notes TEXT,
        cutoff_offset_minutes INTEGER NOT NULL DEFAULT 0,
        auto_renew BOOLEAN NOT NULL DEFAULT TRUE,
        max_attempts_per_order SMALLINT NOT NULL DEFAULT 1,
        status VARCHAR(20) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL
    );

COMMENT ON TABLE SUBSCRIPTION.subscriptions IS 'One purchase of one or more products, kept for its whole life, with its payments in their own table. Why: docs/decisions/014-subscription-data-model.md.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.items IS 'JSON array, one object per product, each with its own id (deliveries point to it, never to its position): productId and productName as sold, quantity, unitPrice, quantityDiscount, cycleDiscount, totalCycles, remainingCycles, deliveryDays ([{weekday, startHour, endHour}]), status and autoRenew, in camelCase like the API. productId has no foreign key: products are soft-deleted, and the name is copied so a past sale never depends on the catalog. Not validated by the database: the use cases validate it, with the row locked (SELECT ... FOR UPDATE) for any change.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.delivery_weekdays_mask IS 'Weekdays on which at least one active item delivers (bit 0 = Sunday ... bit 6 = Saturday): a filter for the delivery cron, which then reads the items of that day. Derived from items: rewritten in the same UPDATE as any change to an item''s schedule or status, or the cron skips or schedules the wrong days.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.cutoff_offset_minutes IS 'Minutes before the delivery window start at which the delivery is generated and locked.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.auto_renew IS 'When true, the subscription renews with a new payment when its first item ends.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.max_attempts_per_order IS 'Maximum number of delivery attempts per generated delivery.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.status IS 'Lifecycle of the purchase as a whole: pending_payment (no delivery until its payment is confirmed), then active.';


CREATE INDEX idx_subscriptions_tenant_id ON SUBSCRIPTION.subscriptions (tenant_id);

CREATE INDEX idx_subscriptions_user_id ON SUBSCRIPTION.subscriptions (user_id);

CREATE INDEX idx_subscriptions_active ON SUBSCRIPTION.subscriptions (tenant_id) WHERE status = 'active';

CREATE TABLE
    SUBSCRIPTION.payments (
        id UUID PRIMARY KEY,
        subscription_id UUID NOT NULL REFERENCES SUBSCRIPTION.subscriptions (id),
        tenant_id UUID NOT NULL REFERENCES iam.tenants (id),
        user_id UUID NOT NULL REFERENCES auth.users (id),
        kind VARCHAR(20) NOT NULL,
        checkout_key UUID,
        external_payment_id VARCHAR(100),
        amount BIGINT NOT NULL,
        status VARCHAR(20) NOT NULL,
        paid_at TIMESTAMPTZ,
        created_at TIMESTAMPTZ NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL
    );

COMMENT ON TABLE SUBSCRIPTION.payments IS 'One charge of a subscription. Its id is the idempotency key sent to the payment provider.';

COMMENT ON COLUMN SUBSCRIPTION.payments.tenant_id IS 'Copied from the subscription, which never changes tenant or customer, so payments are read by tenant without a join.';

COMMENT ON COLUMN SUBSCRIPTION.payments.kind IS 'Why the charge exists. Set by whoever creates it: purchase.';

COMMENT ON COLUMN SUBSCRIPTION.payments.checkout_key IS 'Client-generated idempotency key of a purchase (UUIDv7, its timestamp checked by the API so the index grows at its end); NULL for the other kinds. A retry with the same key returns the existing subscription; the same key from another user is a conflict. To revisit: a separate table cleaned after 24 hours, since the key only matters while the client retries.';

COMMENT ON COLUMN SUBSCRIPTION.payments.external_payment_id IS 'ID of the charge at the payment provider, set when the customer first tries to pay. Another card is tried on the same charge.';

COMMENT ON COLUMN SUBSCRIPTION.payments.amount IS 'Amount of the charge in cents.';

COMMENT ON COLUMN SUBSCRIPTION.payments.status IS 'Financial lifecycle of the charge (domain/payment_status).';

CREATE UNIQUE INDEX idx_payments_checkout_key ON SUBSCRIPTION.payments (checkout_key);

CREATE UNIQUE INDEX idx_payments_external_payment_id ON SUBSCRIPTION.payments (external_payment_id);

CREATE INDEX idx_payments_subscription_id ON SUBSCRIPTION.payments (subscription_id);

CREATE INDEX idx_payments_tenant_id ON SUBSCRIPTION.payments (tenant_id);

CREATE TABLE
    SUBSCRIPTION.subscription_configs (
        tenant_id UUID PRIMARY KEY NOT NULL REFERENCES iam.tenants (id),
        is_open BOOLEAN NOT NULL,
        max_attempts_per_order SMALLINT,
        discount_rules JSONB,
        cutoff_offset_minutes INTEGER,
        order_lead_minutes SMALLINT,
        updated_at TIMESTAMPTZ
    );

COMMENT ON COLUMN SUBSCRIPTION.subscription_configs.is_open IS 'Whether the tenant is accepting new subscriptions.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_configs.max_attempts_per_order IS 'Tenant-level override for max delivery attempts per delivery. Takes precedence over the subscription value when set.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_configs.discount_rules IS 'JSON array of progressive discount rules based on contracted cycle volume.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_configs.cutoff_offset_minutes IS 'Tenant-level override for the cutoff offset in minutes. Takes precedence over the subscription value when set.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_configs.order_lead_minutes IS 'Minimum minutes between placing an order and its delivery window start. With less lead time, the delivery moves to the following week.';

CREATE TABLE
    SUBSCRIPTION.subscription_deliveries (
        id UUID PRIMARY KEY,
        subscription_id UUID NOT NULL REFERENCES SUBSCRIPTION.subscriptions (id),
        scheduled_date TIMESTAMPTZ NOT NULL,
        start_hour SMALLINT NOT NULL,
        end_hour SMALLINT NOT NULL,
        cutoff_at TIMESTAMPTZ NOT NULL,
        items JSONB NOT NULL,
        status VARCHAR(20) NOT NULL,
        delivery_attempts SMALLINT NOT NULL DEFAULT 0,
        max_delivery_attempts SMALLINT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL,
        CONSTRAINT subscription_delivery_unique UNIQUE (subscription_id, scheduled_date)
    );

COMMENT ON TABLE SUBSCRIPTION.subscription_deliveries IS 'One delivery of a subscription: the items that start at the same hour on the same day go together, items at other hours go in deliveries of their own. The unique key keeps the cron from creating one twice.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.scheduled_date IS 'Day and start hour of the delivery, in UTC.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.start_hour IS 'Start of the delivery window (0-23), in the tenant''s timezone.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.end_hour IS 'End of the delivery window (0-23), in the tenant''s timezone. Items that start together but end at different hours share the shortest window.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.cutoff_at IS 'Deadline for changes to this delivery; locked after it.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.items IS 'JSON array of what this delivery carries, copied from the subscription items when it is created (itemId, productId, productName, quantity). A later change to the subscription never rewrites it; before the cutoff, a change updates it.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.delivery_attempts IS 'Number of delivery attempts already made.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.max_delivery_attempts IS 'Maximum attempts before marking the delivery as permanently failed.';

CREATE INDEX idx_subscription_deliveries_subscription_id ON SUBSCRIPTION.subscription_deliveries (subscription_id);

CREATE INDEX idx_subscription_deliveries_scheduled_date ON SUBSCRIPTION.subscription_deliveries (scheduled_date);

CREATE INDEX idx_subscription_deliveries_status ON SUBSCRIPTION.subscription_deliveries (status);

-- +goose Down
DROP TABLE IF EXISTS SUBSCRIPTION.subscription_deliveries;

DROP TABLE IF EXISTS SUBSCRIPTION.subscription_configs;

DROP TABLE IF EXISTS SUBSCRIPTION.payments;

DROP TABLE IF EXISTS SUBSCRIPTION.subscriptions;

DROP SCHEMA IF EXISTS SUBSCRIPTION;
