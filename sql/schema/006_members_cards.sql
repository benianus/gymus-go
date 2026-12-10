-- +goose Up
create table members_cards
(
    id            integer primary key generated always as identity ,
    join_date     date       not null default current_date,
    member_id     integer unique  not null references members(id) on delete cascade ,
    membership_id integer unique not null references memberships(id) on delete cascade,
    created_by    integer not null references users (id) on delete cascade,
    created_at    timestamp not null default current_timestamp,
    updated_at    timestamp not null default current_timestamp
);

-- +goose Down
drop table members_cards;
