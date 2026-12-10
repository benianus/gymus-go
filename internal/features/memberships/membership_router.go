package memberships

import (
	"net/http"
)

type MembershipRouter struct {
	handler *MembershipHandler
}

func NewMembershipRouter(h *MembershipHandler) *MembershipRouter {
	return &MembershipRouter{
		handler: h,
	}
}

func (r *MembershipRouter) Router(mux *http.ServeMux) {
	/**
	 * membership
	 */
	mux.HandleFunc("GET /api/members", r.handler.GetAllMembers)
	mux.HandleFunc("GET /api/members/{memberId}", r.handler.GetMemberCard)
	mux.HandleFunc("POST /api/members", r.handler.RegisterMemberhsip)
	mux.HandleFunc("POST /api/members/{memberId}/renew", r.handler.RenewMembership)
	mux.HandleFunc("POST /api/members/record/{memberId}/attendance", r.handler.RecordAttandance)
	mux.HandleFunc("PUT /api/members/{memberId}", r.handler.UpdateMember)
	mux.HandleFunc("DELETE /api/members/{memberId}", r.handler.DeleteMember)
	mux.HandleFunc("GET /api/members/recent-checks", r.handler.GetRecentChecksInMembers)
}
