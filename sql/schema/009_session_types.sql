-- +goose Up
create table session_types
(
    id         integer primary key generated always as identity ,
    name       varchar(100) not null,
    price      numeric      not null check (price > 0),
    created_at timestamp not null default current_timestamp,
    updated_at timestamp not null default current_timestamp
);

-- +goose Down
drop table session_types;
