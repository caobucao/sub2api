-- Aurora activity lottery. Balance awards are recorded and credited in the draw transaction.
CREATE TABLE IF NOT EXISTS lottery_activities (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(16) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'paused', 'closed')),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    -- Cumulative redeemed face value required for one draw.
    min_redeem_value DECIMAL(20, 8) NOT NULL DEFAULT 100
        CHECK (min_redeem_value > 0 AND min_redeem_value <> 'NaN'::numeric),
    free_prize_max_value DECIMAL(20, 8) NOT NULL DEFAULT 0.30
        CHECK (free_prize_max_value >= 0 AND free_prize_max_value <> 'NaN'::numeric),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS lottery_prizes (
    id BIGSERIAL PRIMARY KEY,
    activity_id BIGINT NOT NULL REFERENCES lottery_activities(id),
    name VARCHAR(120) NOT NULL,
    kind VARCHAR(16) NOT NULL CHECK (kind IN ('balance', 'no_prize')),
    value DECIMAL(20, 8) NOT NULL,
    weight INTEGER NOT NULL CHECK (weight BETWEEN 1 AND 1000000),
    sort_order INTEGER NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    stock_total BIGINT NOT NULL DEFAULT 0 CHECK (stock_total >= 0),
    awarded BIGINT NOT NULL DEFAULT 0 CHECK (awarded >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (activity_id, id),
    CHECK (
        (kind = 'balance' AND value > 0 AND value <> 'NaN'::numeric AND awarded <= stock_total)
        OR (kind = 'no_prize' AND value = 0 AND stock_total = 0)
    )
);

CREATE TABLE IF NOT EXISTS lottery_draw_records (
    id BIGSERIAL PRIMARY KEY,
    activity_id BIGINT NOT NULL REFERENCES lottery_activities(id),
    -- Keep draw history even if an account is deleted.
    user_id BIGINT NOT NULL,
    request_key VARCHAR(128) NOT NULL,
    source VARCHAR(16) NOT NULL CHECK (source IN ('free', 'redeem_code')),
    source_redeem_total NUMERIC,
    source_redeem_threshold DECIMAL(20, 8),
    source_redeem_draw_number BIGINT,
    prize_id BIGINT NOT NULL,
    prize_kind VARCHAR(16) NOT NULL CHECK (prize_kind IN ('balance', 'no_prize')),
    prize_name VARCHAR(120) NOT NULL,
    prize_value DECIMAL(20, 8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (activity_id, user_id, request_key),
    FOREIGN KEY (activity_id, prize_id) REFERENCES lottery_prizes(activity_id, id),
    CHECK (
        (source = 'free' AND source_redeem_total IS NULL
            AND source_redeem_threshold IS NULL AND source_redeem_draw_number IS NULL)
        OR (source = 'redeem_code'
            AND source_redeem_threshold IS NOT NULL AND source_redeem_threshold > 0
            AND source_redeem_threshold <> 'NaN'::numeric
            AND source_redeem_draw_number IS NOT NULL AND source_redeem_draw_number > 0
            AND source_redeem_total IS NOT NULL AND source_redeem_total < 'Infinity'::numeric
            AND source_redeem_total >= source_redeem_threshold * source_redeem_draw_number)
    ),
    CHECK (
        (prize_kind = 'balance' AND prize_value > 0 AND prize_value <> 'NaN'::numeric)
        OR (prize_kind = 'no_prize' AND prize_value = 0)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_lottery_draw_free_once
    ON lottery_draw_records (activity_id, user_id) WHERE source = 'free';

CREATE UNIQUE INDEX IF NOT EXISTS idx_lottery_draw_redeem_number
    ON lottery_draw_records (activity_id, user_id, source_redeem_draw_number) WHERE source = 'redeem_code';

CREATE INDEX IF NOT EXISTS idx_lottery_draw_activity_history
    ON lottery_draw_records (activity_id, id DESC);

CREATE INDEX IF NOT EXISTS idx_lottery_draw_user_history
    ON lottery_draw_records (activity_id, user_id, id DESC);
