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
        limit 1)::text as checked_date,
        (select mr.renewed_date
        from membership_renewals mr
        where mr.member_id = $1
        order by mr.renewed_date desc
        limit 1)::text as last_renewal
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

-- name: CreateMember :one
insert into members (first_name, last_name, birthdate, email, phone_number, address, created_by, created_at, updated_at)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id;

-- name: SaveMemberDocument :exec
insert into member_documents (birth_certificate, medical_certificate, personal_photo, parental_authorization, member_id, added_by, created_at, updated_at)
values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetMembershipTypeByName :one
select id
from membership_types
where name = $1;

-- name: CreateMembership :one
insert into memberships (member_id, start_date, end_date, membership_type_id, created_by, created_at, updated_at)
values ($1, $2, $3, $4, $5, $6, $7)
returning id;

-- name: CreateMemberCard :exec
insert into members_cards (join_date, member_id, membership_id, created_by, created_at, updated_at)
values ($1, $2, $3, $4, $5, $6);

-- name: RecordAttendance :exec
insert into member_attendances (checked_date, member_id, created_by, created_at, updated_at)
values ($1, $2, $3, $4, $5);

-- name: RenewMembership :exec
update memberships
set start_date = $1,
    end_date = $2
where member_id = $3 and created_by = $4;

-- name: DeleteMember :exec
delete from members
where id = $1 and created_by = $2;

-- name: UpdateMember :exec
update members
set email = $1,
    phone_number = $2,
    address = $3,
    updated_at = $4
where id = $5 and created_by = $6;

-- name: UpdateMemberDocuments :exec
update member_documents
set medical_certificate = $1,
    birth_certificate = $2,
    personal_photo = $3,
    parental_authorization = $4,
    updated_at = $5
where member_id = $6 and added_by = $7;

-- name: UpdateMembershipType :exec
update memberships
set membership_type_id = (select id
                        from membership_types
                        where name = $1),
    updated_at = $2
where member_id = $3
and  created_by = $4;


-- name: GetMemberCheckDate :one
select ma.checked_date as checked_date
from  member_attendances ma
where ma.member_id = $1 and ma.created_by = $2
order by ma.checked_date desc
limit 1;

-- name: GetMemberLastRenewalDate :one
select mr.renewed_date as last_renewal
from membership_renewals mr
where mr.member_id = $1 and mr.created_by = $2
order by mr.renewed_date desc
limit 1;

-- name: GetMembershipEndDate :one
select ms.end_date
    from memberships ms
    where member_id = $1 and created_by = $2;

-- name: GetMemberDocumentsByMemberId :one
select md.medical_certificate, md.birth_certificate, md.personal_photo, md.parental_authorization
from member_documents md
where member_id = $1 and added_by = $2;
