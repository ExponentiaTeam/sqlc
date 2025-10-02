-- name: GetProduct :one
SELECT id, name, tags, categories, prices, features
FROM products
WHERE id = @id;

-- name: ListProducts :many
SELECT id, name, tags, categories, prices, features
FROM products
ORDER BY name;

-- name: CreateProduct :exec
INSERT INTO products (id, name, tags, categories, prices, features)
VALUES (@id, @name, @tags, @categories, @prices, @features);

-- name: UpdateProductTags :exec
UPDATE products
SET tags = @tags
WHERE id = @id;

-- name: FindProductsByTag :many
SELECT id, name, tags, categories
FROM products
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag = @tag
);

-- name: FindProductsByTags :many
SELECT id, name, tags, categories
FROM products
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tags)
);

-- name: FindProductsByCategory :many
SELECT id, name, tags, categories
FROM products
WHERE @category IN UNNEST(categories);

-- name: ListProductsWithTagCount :many
SELECT
  id,
  name,
  tags,
  ARRAY_LENGTH(tags) as tag_count
FROM products
ORDER BY tag_count DESC;

-- name: ListProductsWithUnnestedTags :many
SELECT
  p.id,
  p.name,
  tag
FROM products p
CROSS JOIN UNNEST(p.tags) AS tag
WHERE p.id = @product_id;

-- name: GetProductsWithPriceRange :many
SELECT id, name, prices
FROM products
WHERE EXISTS(
  SELECT 1 FROM UNNEST(prices) AS price
  WHERE price BETWEEN @min_price AND @max_price
);

-- name: AggregateTagsFromProducts :many
SELECT tag, COUNT(*) as product_count
FROM products
CROSS JOIN UNNEST(tags) AS tag
GROUP BY tag
ORDER BY product_count DESC;

-- name: GetProductsWithAllCategories :many
SELECT id, name, categories
FROM products
WHERE (
  SELECT COUNT(DISTINCT cat)
  FROM UNNEST(categories) AS cat
  WHERE cat IN UNNEST(@required_categories)
) = ARRAY_LENGTH(@required_categories);

-- name: CreateEvent :exec
INSERT INTO events (id, event_type, user_ids, timestamps, metadata)
VALUES (@id, @event_type, @user_ids, @timestamps, @metadata);

-- name: GetEvent :one
SELECT id, event_type, user_ids, timestamps, metadata
FROM events
WHERE id = @id;

-- name: FindEventsByUserId :many
SELECT id, event_type, user_ids, timestamps
FROM events
WHERE @user_id IN UNNEST(user_ids);

-- name: ListEventsWithUserCount :many
SELECT
  id,
  event_type,
  ARRAY_LENGTH(user_ids) as user_count,
  ARRAY_LENGTH(timestamps) as timestamp_count
FROM events
ORDER BY user_count DESC;

-- name: GetEventsWithTimestampRange :many
SELECT id, event_type, timestamps
FROM events
WHERE EXISTS(
  SELECT 1 FROM UNNEST(timestamps) AS ts
  WHERE ts BETWEEN @start_time AND @end_time
);

-- name: UnnestedEventUsers :many
SELECT
  e.id as event_id,
  e.event_type,
  user_id
FROM events e
CROSS JOIN UNNEST(e.user_ids) AS user_id
WHERE e.event_type = @event_type;

-- name: AggregateArrays :one
SELECT
  ARRAY_AGG(DISTINCT tag) as all_tags,
  COUNT(DISTINCT tag) as unique_tag_count
FROM products
CROSS JOIN UNNEST(tags) AS tag;
