package reports

import (
	"net/http"
)

type ReportsRouter struct {
	handler *ReportsHandler
}

func NewReportsRouter(h *ReportsHandler) *ReportsRouter {
	return &ReportsRouter{
		handler: h,
	}
}

func (r *ReportsRouter) Router(mux *http.ServeMux) {
	// sales
	mux.HandleFunc("GET /api/reports/total-sales", r.handler.totalSales)
	mux.HandleFunc("GET /api/reports/total-store-sales", r.handler.totalStoreSales)
	mux.HandleFunc("GET /api/reports/total-sessions-sales", r.handler.totalSessionsSales)
	mux.HandleFunc("GET /api/reports/total-memberships-sales", r.handler.totalMembershipsSales)
	mux.HandleFunc("GET /api/reports/total-active-memberships-sales", r.handler.totalActiveMembershipsSales)
	mux.HandleFunc("GET /api/reports/monthly-sales", r.handler.monthlySales)
	mux.HandleFunc("GET /api/reports/monthly-store-sales", r.handler.monthlyStoreSales)
	mux.HandleFunc("GET /api/reports/monthly-sessions-sales", r.handler.monthlySessionsSales)
	mux.HandleFunc("GET /api/reports/monthly-memberships-sales", r.handler.monthlyMembershipsSales)
	mux.HandleFunc("GET /api/reports/monthly-active-memberships-sales", r.handler.monthlyActiveMembershipsSales)

	// revenus
	mux.HandleFunc("GET /api/reports/total-revenue", r.handler.totalRevenue)
	mux.HandleFunc("GET /api/reports/total-store-revenue", r.handler.totalStoreRevenue)
	mux.HandleFunc("GET /api/reports/total-sessions-revenue", r.handler.totalSessionsRevenue)
	mux.HandleFunc("GET /api/reports/total-memberships-revenue", r.handler.totalMembershipsRevenue)
	mux.HandleFunc("GET /api/reports/total-active-memberships-revenue", r.handler.totalActiveMembershipsRevenue)
	mux.HandleFunc("GET /api/reports/monthly-revenue", r.handler.monthlyRevenue)
	mux.HandleFunc("GET /api/reports/monthly-store-revenue", r.handler.monthlyStoreRevenue)
	mux.HandleFunc("GET /api/reports/monthly-sessions-revenue", r.handler.monthlySessionsRevenue)
	mux.HandleFunc("GET /api/reports/monthly-memberships-revenue", r.handler.monthlyMembershipsRevenue)
	mux.HandleFunc("GET /api/reports/monthly-active-memberships-revenue", r.handler.monthlyActiveMembershipsRevenue)
	mux.HandleFunc("GET /api/reports/today-revenue", r.handler.todayRevenue)

}
