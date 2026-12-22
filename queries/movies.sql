-- name: InsertMovie :exec
INSERT INTO movies(id, title, year, director, genre, duration_minutes, wikidata_id, poster_url, rating)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (id) DO UPDATE
SET genre = EXCLUDED.genre,
    duration_minutes = EXCLUDED.duration_minutes,
    wikidata_id = EXCLUDED.wikidata_id,
    poster_url = EXCLUDED.poster_url,
    rating = EXCLUDED.rating;

-- name: GetMoviesRange :many
SELECT *
FROM movies
WHERE id BETWEEN sqlc.arg('from') AND sqlc.arg('to')
ORDER BY id;

-- name: GetLastMovie :one
SELECT *
FROM movies
WHERE id = (SELECT MAX(id) FROM movies);

-- name: GetSavedMoviesIDs :many
SELECT id
FROM movies
WHERE genre IS NOT NULL
   OR duration_minutes IS NOT NULL
   OR wikidata_id IS NOT NULL
   OR poster_url IS NOT NULL
   OR rating IS NOT NULL;

-- name: GetMoviesForIndex :many
SELECT id, title, director
FROM movies;

-- name: GetMoviesByIDs :many
SELECT *
FROM movies
WHERE id = ANY(sqlc.arg(ids)::bigint[]);

-- name: GetMovieCountsByYear :many
SELECT year, COUNT(*) AS movie_count
FROM movies
GROUP BY year
ORDER BY year;