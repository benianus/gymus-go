package reports

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type ReportsRouter struct {
	handler *ReportsHandler
	mw      *middleware.Middleware
}

func NewReportsRouter(h *ReportsHandler, mw *middleware.Middleware) *ReportsRouter {
	return &ReportsRouter{
		handler: h,
		mw:      mw,
	}
}

func (r *ReportsRouter) Router(mux *http.ServeMux) {
	// sales
	mux.Handle(
		"GET /api/reports/total-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-store-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalStoreSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-sessions-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalSessionsSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-memberships-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalMembershipsSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-active-memberships-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalActiveMembershipsSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlySales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-store-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyStoreSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-sessions-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlySessionsSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-memberships-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyMembershipsSales),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-active-memberships-sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyActiveMembershipsSales),
			r.mw.AuthenticationMiddleware,
		),
	)

	// revenus
	mux.Handle(
		"GET /api/reports/total-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-store-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalStoreRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-sessions-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalSessionsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-memberships-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalMembershipsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/total-active-memberships-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.totalActiveMembershipsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-store-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyStoreRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-sessions-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlySessionsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-memberships-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyMembershipsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/monthly-active-memberships-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.monthlyActiveMembershipsRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"GET /api/reports/today-revenue",
		middleware.Chain(
			http.HandlerFunc(r.handler.todayRevenue),
			r.mw.AuthenticationMiddleware,
		),
	)

}
