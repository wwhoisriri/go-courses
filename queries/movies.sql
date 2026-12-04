-- name: InsertMovie :exec
INSERT INTO movies(id, title, year, director)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO NOTHING;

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
FROM movies;

-- name: GetMoviesForIndex :many
SELECT id, title, director
FROM movies;

-- name: GetMoviesByIDs :many
SELECT *
FROM movies
WHERE id = ANY(sqlc.arg(ids)::bigint[]);