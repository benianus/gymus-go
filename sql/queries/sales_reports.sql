-- name: GetTotalSales :one
with memberships_total_sales as (select count(m.id) as memberships_result
                            from memberships m
                            where m.created_by = $1),
sessions_total_sales as (select count(s.id) as sessions_result
                        from sessions s
                        where s.created_by = $1),
store_total_sales as (select count(sa.id) as store_result
                    from sales sa
                    where sa.made_by = $1)

select memberships_result + sessions_result + store_result as total_sales
from memberships_total_sales,
    sessions_total_sales,
    store_total_sales;

-- name: GetMonthlySales :one
with memberships_monthly_sales as (select count(m.id) as memberships_result
                                from memberships m
                                where m.created_by = $1
                                and extract(month from current_date) = extract(month from m.created_at)),
    sessions_monthly_sales as (select count(s.id) as sessions_result
                            from sessions s
                            where s.created_by = $1
                                and extract(month from current_date) = extract(month from s.created_at)),
    store_monthly_sales as (select count(sa.id) as store_result
                        from sales sa
                        where sa.made_by = $1
                            and extract(month from current_date) = extract(month from sa.created_at))

select memberships_result + sessions_result + store_result as total_sales
from memberships_monthly_sales,
    sessions_monthly_sales,
    store_monthly_sales;

-- name: GetTotalStoreSales :one
select count(id) as store_result
from sales
where made_by = $1;

-- name: GetMonthlyStoreSales :one
select count(id) as store_result
from sales
where made_by = $1
and extract(month from current_date) = extract(month from created_at);

-- name: GetTotalSessionsSales :one
select count(id) as sessions_result
from sessions
where created_by = $1;

-- name: GetMonthlySessionsSales :one
select count(id) as sessions_result
from sessions
where created_by = $1
and extract(month from current_date) = extract(month from created_at);

-- name: GetTotalMembershipsSales :one
select count(id) as memberships_result
from memberships
where created_by = $1;

-- name: GetMonthlyMembershipsSales :one
select count(id) as memberships_result
from memberships
where created_by = $1
and extract(month from current_date) = extract(month from created_at);

-- name: GetTotalActiveMembershipsSales :one
select count(id) as memberships_result
from memberships
where created_by = $1
and end_date > current_date;

-- name: GetMonthlyActiveMembershipsSales :one
select count(id) as memberships_result
from memberships
where created_by = $1
and end_date > current_date
    and extract(month from current_date) = extract(month from created_at);
