-- name: GetAllMembers :many
select
        m.id,
        m.first_name,
        m.last_name,
        m.email,
        m.phone_number,
        m.address,
        m.birthdate,
        md.personal_photo,
        ms.end_date,
        m.created_at,
        m.updated_at,
        count(m.id) over() as total_items
from members m
            join member_documents md on m.id = md.member_id
            join memberships ms on m.id = ms.member_id
            join users u on m.created_by = u.id
where u.id = $1
order by m.created_at desc
limit $2 offset $3;

-- name: GetMemberCard :one
select  mc.id as member_card_id,
        m.id as member_id,
        m.first_name,
        m.last_name,
        m.birthdate,
        mc.join_date,
        ms.start_date,
        ms.end_date,
        md.personal_photo,
        (select ma.checked_date
        from  member_attendances ma
        where ma.member_id = $1
        order by ma.checked_date desc
        limit 1) as check_date,
        (select mr.renewed_date
        from membership_renewals mr
        where mr.member_id = $1
        order by mr.renewed_date desc
        limit 1) as last_renewal
from members m
join members_cards mc on mc.member_id = m.id
join memberships ms on ms.member_id = m.id
join member_documents md on md.member_id = m.id
join users u on u.id = m.created_by
where m.id = $1 and u.id = $2;

-- name: GetRecentChecksInMembers :many
select m.id,
        m.first_name,
        m.last_name,
        md.personal_photo,
        (select mt.name
        from membership_types mt
        where mt.id = ms.membership_type_id) as membership_type,
        ms.end_date > current_date as status,
        ma.created_at as checked_in_at
from members m
            join memberships ms ON m.id = ms.member_id
            join member_documents md on m.id = md.member_id
            join member_attendances ma on m.id = ma.member_id
            join users u on m.created_by = u.id
where u.id = $1
order by ma.created_at desc
limit 2;
