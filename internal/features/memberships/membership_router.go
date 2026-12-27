package memberships

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type MembershipRouter struct {
	h  *MembershipHandler
	mw *middleware.Middleware
}

func NewMembershipRouter(
	h *MembershipHandler,
	mw *middleware.Middleware,
) *MembershipRouter {
	return &MembershipRouter{
		h:  h,
		mw: mw,
	}
}

func (r *MembershipRouter) Router(mux *http.ServeMux) {
	/**
	 * membership
	 */
	mux.Handle(
		"GET /api/members",
		middleware.Chain(
			http.HandlerFunc(r.h.GetAllMembers),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/members/{memberId}",
		middleware.Chain(
			http.HandlerFunc(r.h.GetMemberCard),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/members/recent-checks",
		middleware.Chain(
			http.HandlerFunc(r.h.GetRecentChecksInMembers),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"POST /api/members",
		middleware.Chain(
			http.HandlerFunc(r.h.RegisterMembership),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"POST /api/members/{memberId}/renew",
		middleware.Chain(
			http.HandlerFunc(r.h.RenewMembership),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"POST /api/members/record/{memberId}/attendance",
		middleware.Chain(
			http.HandlerFunc(r.h.RecordAttendance),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"PUT /api/members/{memberId}",
		middleware.Chain(
			http.HandlerFunc(r.h.UpdateMember),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"DELETE /api/members/{memberId}",
		middleware.Chain(
			http.HandlerFunc(r.h.DeleteMember),
			r.mw.AuthenticationMiddleware,
		),
	)
}

func Handle(
	mux *http.ServeMux,
	pattern string,
	handler http.HandlerFunc,
	middlewares ...middleware.MiddlewareFunc,
) {
	mux.Handle(pattern, middleware.Chain(handler, middlewares...))
}
