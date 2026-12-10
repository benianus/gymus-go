-- +goose Up
create table member_attendances
(
    id           integer primary key generated always as identity ,
    checked_date date not null default current_date,
    member_id    integer  not null references members (id) on delete cascade,
    created_by   integer  not null references users (id) on delete cascade,
    created_at   timestamp not null default current_timestamp,
    updated_at   timestamp not null default current_timestamp
);

-- +goose Down
drop table member_attendances;
