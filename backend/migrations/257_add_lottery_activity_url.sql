ALTER TABLE lottery_activities
    ADD COLUMN IF NOT EXISTS activity_url TEXT;

-- Backfill legacy links only. An explicit empty string hides the header entry.
UPDATE lottery_activities
SET activity_url = '/' || slug || '/recap.html'
WHERE activity_url IS NULL;

ALTER TABLE lottery_activities
    ALTER COLUMN activity_url SET DEFAULT '',
    ALTER COLUMN activity_url SET NOT NULL;
