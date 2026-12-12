-- challenge: manifest challenges (content-model.md "Challenge"). A manifest submission keeps the learner's files
-- (name -> content; language 'yaml', code ''); challenge_hints holds the hints a learner opened, one row per hint
-- (each costs the pack's hint penalty on the first accepted submission's XP).

-- +goose Up
ALTER TABLE challenge_submissions ADD COLUMN files jsonb;

CREATE TABLE challenge_hints (
    user_id   bigint      NOT NULL REFERENCES users (id),
    course_id text        NOT NULL,
    item_id   text        NOT NULL,
    n         integer     NOT NULL,
    opened_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, course_id, item_id, n)
);

-- +goose Down
DROP TABLE challenge_hints;
ALTER TABLE challenge_submissions DROP COLUMN files;
