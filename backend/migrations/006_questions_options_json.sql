-- Stores multiple-choice options (A-E with scores) directly as a JSON column on questions
-- and removes the separate question_options table.
-- Backend startup and cmd/seed apply this migration idempotently via db.EnsureQuestionsOptionsJSONSchema.
ALTER TABLE questions
  ADD COLUMN options JSON NULL AFTER image_url;

UPDATE questions q
LEFT JOIN (
  SELECT
    question_id,
    JSON_ARRAYAGG(
      JSON_OBJECT('key', option_key, 'text', option_text, 'score', score)
    ) AS opts
  FROM (
    SELECT question_id, option_key, option_text, score
    FROM question_options
    ORDER BY question_id ASC, option_key ASC
  ) ordered_opts
  GROUP BY question_id
) aggregated ON aggregated.question_id = q.id
SET q.options = COALESCE(aggregated.opts, JSON_ARRAY());

ALTER TABLE questions
  MODIFY COLUMN options JSON NOT NULL;

DROP TABLE IF EXISTS question_options;
