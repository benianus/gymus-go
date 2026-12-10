-- +goose Up
create table sales
(
    id          integer primary key generated always as identity ,
    product_id  integer     not null references products (id) on delete cascade,
    quantity    integer     not null,
    total_price numeric not null check ( total_price > 0 ),
    made_by     integer     not null default null references users (id) on delete cascade,
    created_at  timestamp not null default current_timestamp,
    updated_at  timestamp not null default current_timestamp
);

-- +goose Down
drop table sales;
