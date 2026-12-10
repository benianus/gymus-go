-- name: GetAllUsers :many
select id, username, role, created_at, updated_at
from users;

-- name: GetUserById :one
select id, username, password, role, created_at, updated_at
from users
where id = $1;

-- name: GetUserByUsername :one
select id, username, password, role, created_at, updated_at
from users
where username = $1;

-- name: CreateUser :one
insert into users (username, password, role, created_at, updated_at)
values ($1, $2, $3, $4, $5)
returning *;
