-- name: ListVenues :many
SELECT *
FROM venue
WHERE city = @city
ORDER BY name;

-- name: DeleteVenue :exec
DELETE FROM venue
WHERE slug = @slug;

-- name: GetVenue :one
SELECT *
FROM venue
WHERE slug = @slug AND city = @city;

-- name: CreateVenue :exec
INSERT INTO venue (
    id,
    slug,
    name,
    city,
    created_at,
    spotify_playlist,
    status,
    statuses,
    tags
) VALUES (
    @id,
    @slug,
    @name,
    @city,
    CURRENT_TIMESTAMP(),
    @spotify_playlist,
    @status,
    @statuses,
    @tags
);

-- name: UpdateVenueName :exec
UPDATE venue
SET name = @name
WHERE slug = @slug;

-- name: VenueCountByCity :many
SELECT
    city,
    count(*) as count
FROM venue
GROUP BY 1
ORDER BY 1;
