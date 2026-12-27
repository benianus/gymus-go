-- name: GetTotalRevenue :one
with memberships_total_revenue as (select case
                                            when sum(mt.price) is null then 0
                                            else sum(mt.price) end as total_memberships_price
                                from memberships m
                                            join membership_types mt on m.membership_type_id = mt.id
                                where m.created_by = $1),
    sessions_total_revenue as (select case
                                        when sum(st.price) is null then 0
                                        else sum(st.price) end as total_sessions_price
                                from sessions s
                                        join session_types st on s.session_type_id = s.id
                                where s.created_by = $1),
    store_total_revenue as (select case
                                        when sum(s.total_price) is null then 0
                                        else sum(s.total_price) end as total_store_price
                            from sales s
                            where s.made_by = $1)

select total_memberships_price + total_sessions_price + total_store_price as total_revenue
from memberships_total_revenue,
    sessions_total_revenue,
    store_total_revenue;

-- name: GetMonthlyRevenue :one
with memberships_monthly_revenue as (select COALESCE(sum(mt.price),0) as monthly_memberships_price
                                from memberships m
                                        join membership_types mt on m.membership_type_id = mt.id
                                where m.created_by = $1
                                and extract(month from current_date) = extract(month from m.created_at)),
sessions_monthly_revenue as (select COALESCE(sum(st.price),0) as monthly_sessions_price
                            from sessions s
                                    join session_types st on s.session_type_id = s.id
                            where s.created_by = $1
                                and extract(month from current_date) = extract(month from s.created_at)),
store_monthly_revenue as (select COALESCE(sum(s.total_price),0) as monthly_store_price
                        from sales s
                        where s.made_by = $1
                            and extract(month from current_date) = extract(month from s.created_at))

select monthly_memberships_price + monthly_sessions_price + monthly_store_price as total_revenue
from memberships_monthly_revenue,
sessions_monthly_revenue,
store_monthly_revenue;

-- name: GetTotalStoreRevenue :one
select COALESCE(sum(s.total_price),0) as total_store_price
from sales s
where s.made_by = $1;

-- name: GetMonthlyStoreRevenue :one
select COALESCE(sum(s.total_price),0) as monthly_store_price
from sales s
where s.made_by = $1
and extract(month from current_date) = extract(month from s.created_at);

-- name: GetTotalSessionRevenue :one
select COALESCE(sum(st.price),0) as total_sessions_price
from sessions s
        join session_types st on s.session_type_id = s.id
where s.created_by = $1;

-- name: GetMonthlySessionRevenue :one
select COALESCE(sum(st.price),0) as monthly_sessions_price
from sessions s
        join session_types st on s.session_type_id = s.id
where s.created_by = $1
and extract(month from current_date) = extract(month from s.created_at);

-- name: GetTotalMembershipsRevenue :one
select COALESCE(sum(mt.price),0) as total_memberships_price
from memberships m
        join membership_types mt on m.membership_type_id = mt.id
where m.created_by = $1;

-- name: GetMonthlyMembershipsRevenue :one
select COALESCE(sum(mt.price),0) as total_memberships_price
from memberships m
        join membership_types mt on m.membership_type_id = mt.id
where m.created_by = $1
and extract(month from current_date) = extract(month from m.created_at);

-- name: GetTotalActiveMembershipsRevenue :one
select COALESCE(sum(mt.price),0)as total_memberships_price
from memberships m
        join membership_types mt on m.membership_type_id = mt.id
where m.created_by = $1
and current_date < m.created_at;

-- name: GetMonthlyActiveMembershipsRevenue :one
select COALESCE(sum(mt.price),0) as total_memberships_price
from memberships m
        join membership_types mt on m.membership_type_id = mt.id
where m.created_by = $1
and extract(month from current_date) = extract(month from m.created_at)
and current_date < m.created_at;

-- name: GetTodayRevenue :one
with membership_today_revenue as (select coalesce(sum(mt.price), 0) as today_revenue
                                  from memberships m
                                           join membership_types mt on m.membership_type_id = mt.id
                                  where current_date = cast(m.created_at as date)
                                    and m.member_id = $1),
     sessions_today_revenue as (select coalesce(sum(st.price), 0) as today_revenue
                                from sessions s
                                         join session_types st on s.session_type_id = s.id
                                where current_date = cast(s.created_at as date)
                                  and s.created_by = $1),
     store_today_revenue as (select coalesce(sum(sa.total_price), 0) as today_revenue
                             from sales sa
                             where current_date = cast(sa.created_at as date)
                               and sa.made_by = $1)
select mtr.today_revenue + str.today_revenue + ptr.today_revenue
from membership_today_revenue mtr,
     sessions_today_revenue str,
     store_today_revenue ptr;