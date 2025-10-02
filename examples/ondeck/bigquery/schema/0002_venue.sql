-- status valid values: 'open', 'closed'
-- Venues can be either open or closed

CREATE TABLE venues (
    id               INT64 NOT NULL,
    dropped          STRING,
    status           STRING NOT NULL,
    statuses         ARRAY<STRING>,
    slug             STRING NOT NULL,
    name             STRING NOT NULL,
    city             STRING NOT NULL,
    spotify_playlist STRING NOT NULL,
    songkick_id      STRING,
    tags             ARRAY<STRING>
);
-- Venues are places where music happens
-- slug: This value appears in public URLs
