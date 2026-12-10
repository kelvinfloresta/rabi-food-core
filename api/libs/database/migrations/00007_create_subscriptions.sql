-- +goose Up
CREATE SCHEMA IF NOT EXISTS SUBSCRIPTION;

CREATE TABLE
    SUBSCRIPTION.subscriptions (
        id UUID PRIMARY KEY,
        root_subscription_id UUID NOT NULL REFERENCES SUBSCRIPTION.subscriptions (id),
        tenant_id UUID NOT NULL REFERENCES iam.tenants (id),
        user_id UUID NOT NULL REFERENCES auth.users (id),
        items JSONB NOT NULL DEFAULT '[]',
        delivery_weekdays_mask SMALLINT NOT NULL DEFAULT 0,
        notes TEXT,
        cutoff_offset_minutes INTEGER NOT NULL DEFAULT 0,
        auto_renew BOOLEAN NOT NULL DEFAULT TRUE,
        max_attempts_per_order SMALLINT NOT NULL DEFAULT 1,
        status VARCHAR(20) NOT NULL,
        checkout_key UUID,
        amount BIGINT NOT NULL,
        external_payment_id VARCHAR(100),
        paid_at TIMESTAMPTZ,
        next_charge_at TIMESTAMPTZ,
        charge_attempts SMALLINT NOT NULL DEFAULT 0,
        last_charge_error VARCHAR(100),
        created_at TIMESTAMPTZ NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL
    );

COMMENT ON TABLE SUBSCRIPTION.subscriptions IS 'One period of a subscription, with the single payment that covers it. A renewal is a new row with the same root. Why: docs/decisions/015-subscription-period-carries-its-payment.md.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.root_subscription_id IS 'The stable identity of the subscription across its periods: the first period points to itself, and each renewal to that first period.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.items IS 'JSON array, one object per product, identified by productId, which appears only once (deliveries point to it, never to its position): productId and productName as sold, quantity, unitPrice, quantityDiscount, cycleDiscount, totalCycles, remainingCycles, deliveryDays ([{weekday, startHour, endHour}]), status and autoRenew, in camelCase like the API. productId has no foreign key: products are soft-deleted, and the name is copied so a past sale never depends on the catalog. Not validated by the database: the use cases validate it, with the row locked (SELECT ... FOR UPDATE) for any change.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.delivery_weekdays_mask IS 'Weekdays on which at least one active item delivers (bit 0 = Sunday ... bit 6 = Saturday): a filter for the delivery cron, which then reads the items of that day. Derived from items: rewritten in the same UPDATE as any change to an item''s schedule or status, or the cron skips or schedules the wrong days.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.cutoff_offset_minutes IS 'Minutes before the delivery window start at which the delivery is generated and locked.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.auto_renew IS 'When true, the subscription renews with a new payment when its first item ends.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.max_attempts_per_order IS 'Maximum number of delivery attempts per generated delivery.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.status IS 'Lifecycle of the period: pending_payment (no delivery until its payment is confirmed), then active.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.checkout_key IS 'Client-generated idempotency key of a purchase (UUIDv7, its timestamp checked by the API so the index grows at its end); NULL for renewals. A retry with the same key returns the existing subscription; the same key from another user is a conflict. To revisit: a separate table cleaned after 24 hours, since the key only matters while the client retries.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.amount IS 'Amount the period costs, in cents, charged once. The row id is the idempotency key sent to the payment provider.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.external_payment_id IS 'ID of the charge at the payment provider, set when the customer first tries to pay. Another card is tried on the same charge.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.paid_at IS 'When the provider confirmed the payment (the time of its event, not of its arrival).';


COMMENT ON COLUMN SUBSCRIPTION.subscriptions.next_charge_at IS 'The charge queue: when the next attempt to charge the saved card is due. Set when the customer asks to pay with a card already set up; NULL keeps the period out of the queue (never asked, paid, or retrying is pointless). The worker claims due rows with FOR UPDATE SKIP LOCKED and moves this forward as a lease, so a crashed attempt is retried. Why: docs/decisions/016-charge-queue-after-card-setup.md.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.charge_attempts IS 'Attempts the queue made since the customer last asked to pay; it sets the wait before the next one.';

COMMENT ON COLUMN SUBSCRIPTION.subscriptions.last_charge_error IS 'Error code of the last failed attempt (e.g. PAYMENT_DECLINED), for support and for the customer to be told; NULL after a new request.';

CREATE INDEX idx_subscriptions_tenant_id ON SUBSCRIPTION.subscriptions (tenant_id);

CREATE INDEX idx_subscriptions_user_id ON SUBSCRIPTION.subscriptions (user_id);

CREATE INDEX idx_subscriptions_active ON SUBSCRIPTION.subscriptions (tenant_id) WHERE status = 'active';

CREATE INDEX idx_subscriptions_root_subscription_id ON SUBSCRIPTION.subscriptions (root_subscription_id);

CREATE UNIQUE INDEX idx_subscriptions_checkout_key ON SUBSCRIPTION.subscriptions (checkout_key);

CREATE UNIQUE INDEX idx_subscriptions_external_payment_id ON SUBSCRIPTION.subscriptions (external_payment_id);

CREATE INDEX idx_subscriptions_next_charge_at ON SUBSCRIPTION.subscriptions (next_charge_at) WHERE next_charge_at IS NOT NULL;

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

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.items IS 'JSON array of what this delivery carries, copied from the subscription items when it is created (productId, productName, quantity). A later change to the subscription never rewrites it; before the cutoff, a change updates it.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.delivery_attempts IS 'Number of delivery attempts already made.';

COMMENT ON COLUMN SUBSCRIPTION.subscription_deliveries.max_delivery_attempts IS 'Maximum attempts before marking the delivery as permanently failed.';

CREATE INDEX idx_subscription_deliveries_subscription_id ON SUBSCRIPTION.subscription_deliveries (subscription_id);

CREATE INDEX idx_subscription_deliveries_scheduled_date ON SUBSCRIPTION.subscription_deliveries (scheduled_date);

CREATE INDEX idx_subscription_deliveries_status ON SUBSCRIPTION.subscription_deliveries (status);

-- +goose Down
DROP TABLE IF EXISTS SUBSCRIPTION.subscription_deliveries;

DROP TABLE IF EXISTS SUBSCRIPTION.subscription_configs;

DROP TABLE IF EXISTS SUBSCRIPTION.subscriptions;

DROP SCHEMA IF EXISTS SUBSCRIPTION;
