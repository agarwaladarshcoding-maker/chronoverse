-- A paused workflow keeps its pending jobs but the scheduler does not dispatch
-- them. NULL means not paused; the value records when the pause began.
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS paused_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NULL;
