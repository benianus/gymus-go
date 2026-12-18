package memberships

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type MembershipRouter struct {
	handler *MembershipHandler
	mw      *middleware.Middleware
}

func NewMembershipRouter(h *MembershipHandler, mw *middleware.Middleware) *MembershipRouter {
	return &MembershipRouter{
		handler: h,
		mw:      mw,
	}
}

func (r *MembershipRouter) Router(mux *http.ServeMux) {
	/**
	 * membership
	 */

	mux.Handle(
		"GET /api/members",
		r.mw.AuthenticationMiddleware(http.HandlerFunc(r.handler.GetAllMembers)),
	)
	mux.HandleFunc("GET /api/members/{memberId}", r.handler.GetMemberCard)
	mux.HandleFunc("GET /api/members/recent-checks", r.handler.GetRecentChecksInMembers)
	mux.HandleFunc("POST /api/members", r.handler.RegisterMemberhsip)
	mux.HandleFunc("POST /api/members/{memberId}/renew", r.handler.RenewMembership)
	mux.HandleFunc("POST /api/members/record/{memberId}/attendance", r.handler.RecordAttandance)
	mux.HandleFunc("PUT /api/members/{memberId}", r.handler.UpdateMember)
	mux.HandleFunc("DELETE /api/members/{memberId}", r.handler.DeleteMember)
}
