-- +goose Up
create table sessions
(
    id              integer primary key generated always as identity ,
    full_name       varchar(255) not null,
    session_type_id integer          not null references session_types (id) on delete cascade,
    created_by      integer          not null references users (id) on delete cascade,
    created_at      timestamp not null default current_timestamp,
    updated_at      timestamp not null default current_timestamp
);

-- +goose Down
drop table sessions;
