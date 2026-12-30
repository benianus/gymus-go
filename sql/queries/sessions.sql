-- name: GetAllSessions :many
select
    s.id ,
    s.full_name ,
    st.name as session_type ,
    s.created_at ,
    s.updated_at,
    count(s.id) over() as total_items
from sessions s
join session_types st
on s.session_type_id = st.id
where s.created_by = $1
order by s.id desc
limit $2 offset $3;

-- name: CreateSession :exec
insert into sessions (full_name, session_type_id, created_by)
values ($1,
        (select session_types.id
            from session_types
            where name = $2),
        $3);
