-- +goose Up
create table products
(
    id                  integer primary key generated always as identity ,
    product_name        varchar(255) not null,
    product_description text         not null,
    product_image       text         not null,
    quantity            int          not null,
    price               numeric      not null check (price >0),
    added_by            integer         not null references users (id) on delete cascade,
    created_at          timestamp not null default current_timestamp,
    updated_at          timestamp not null default current_timestamp
);

-- +goose Down
drop table products;
