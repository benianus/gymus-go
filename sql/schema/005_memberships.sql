-- +goose Up
create table memberships
(
    id                 integer primary key generated always as identity ,
    member_id          int not null unique references members (id) on delete cascade,
    start_date         date not null        default current_date,
    end_date           date not null        default (current_date + 30),
    membership_type_id integer not null references membership_types (id) on delete cascade,
    created_by         integer not null references users (id) on delete cascade,
    created_at         timestamp not null default current_timestamp,
    updated_at         timestamp not null default current_timestamp
);

-- +goose Down
drop table memberships;
