-- name: GetAllProducts :many
select
    id,
    product_name,
    product_description,
    product_image,
    quantity,
    price,
    added_by,
    created_at,
    updated_at,
    count(products.id) over () as total_items
from products
where added_by = $1
order by id desc
limit $2
offset $3;

-- name: GetProductById :one
select
    id,
    product_name,
    product_image,
    product_description,
    quantity,
    price,
    added_by,
    created_at,
    updated_at
from products where id = $1
and added_by = @userId;

-- name: CreateProduct :exec
insert into products (product_name, quantity, 
                        price, added_by, product_image,
                        product_description, 
                        created_at, updated_at) 
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning id;

-- name: CreateSale :exec
insert into sales(product_id, quantity, 
                    total_price, made_by, 
                    created_at, updated_at) 
VALUES ($1, $2, $3, $4, $5, $6)
returning id;

-- name: DeleteProduct :exec
delete from products
where id = $1 and added_by = $2;

-- name: UpdateProduct :exec
update products set product_name = $1,
product_description = $2,
quantity = $3, 
price = $4, 
product_image = $5
where id = $6 and added_by = $7;

-- name: GetProductImage :one
select product_image 
from products
where id = $1 and added_by = $2;