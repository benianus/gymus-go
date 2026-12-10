package reports

import (
	"net/http"

	"github.com/go-playground/validator/v10"
)

type ReportsHandler struct {
	service  *ReportsService
	validate *validator.Validate
}

func NewReportHandler(s *ReportsService, v *validator.Validate) *ReportsHandler {
	return &ReportsHandler{
		service:  s,
		validate: v,
	}
}

/*
 * revenues
 */
func (h *ReportsHandler) totalRevenue(w http.ResponseWriter, r *http.Request)                    {}
func (h *ReportsHandler) totalSessionsRevenue(w http.ResponseWriter, r *http.Request)            {}
func (h *ReportsHandler) totalStoreRevenue(w http.ResponseWriter, r *http.Request)               {}
func (h *ReportsHandler) totalMembershipsRevenue(w http.ResponseWriter, r *http.Request)         {}
func (h *ReportsHandler) totalActiveMembershipsRevenue(w http.ResponseWriter, r *http.Request)   {}
func (h *ReportsHandler) monthlyRevenue(w http.ResponseWriter, r *http.Request)                  {}
func (h *ReportsHandler) monthlyStoreRevenue(w http.ResponseWriter, r *http.Request)             {}
func (h *ReportsHandler) monthlySessionsRevenue(w http.ResponseWriter, r *http.Request)          {}
func (h *ReportsHandler) monthlyMembershipsRevenue(w http.ResponseWriter, r *http.Request)       {}
func (h *ReportsHandler) monthlyActiveMembershipsRevenue(w http.ResponseWriter, r *http.Request) {}
func (h *ReportsHandler) todayRevenue(w http.ResponseWriter, r *http.Request)                    {}

/*
 * sales
 */
func (h *ReportsHandler) totalSales(w http.ResponseWriter, r *http.Request)                    {}
func (h *ReportsHandler) totalStoreSales(w http.ResponseWriter, r *http.Request)               {}
func (h *ReportsHandler) totalSessionsSales(w http.ResponseWriter, r *http.Request)            {}
func (h *ReportsHandler) totalMembershipsSales(w http.ResponseWriter, r *http.Request)         {}
func (h *ReportsHandler) totalActiveMembershipsSales(w http.ResponseWriter, r *http.Request)   {}
func (h *ReportsHandler) monthlySales(w http.ResponseWriter, r *http.Request)                  {}
func (h *ReportsHandler) monthlyStoreSales(w http.ResponseWriter, r *http.Request)             {}
func (h *ReportsHandler) monthlySessionsSales(w http.ResponseWriter, r *http.Request)          {}
func (h *ReportsHandler) monthlyMembershipsSales(w http.ResponseWriter, r *http.Request)       {}
func (h *ReportsHandler) monthlyActiveMembershipsSales(w http.ResponseWriter, r *http.Request) {}
