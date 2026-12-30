package reports

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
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

func reportsResponse[T int32 | int64 | pgtype.Numeric](
	sales func(context.Context) (T, error),
	w http.ResponseWriter,
	ctx context.Context,
	msg string,
) {
	result, err := sales(ctx)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	slog.Info(msg)
	helpers.ResponseWithJson(w, http.StatusOK, result)
}

/*
 * revenues
 */
func (h *ReportsHandler) totalRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalRevenue,
		w,
		r.Context(),
		"get total revenue request succeed!",
	)
}

func (h *ReportsHandler) totalSessionsRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalSessionsRevenue,
		w,
		r.Context(),
		"get total revenue request succeed!",
	)
}

func (h *ReportsHandler) totalStoreRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalStoreRevenue,
		w,
		r.Context(),
		"get total store revenue request succeed!",
	)
}

func (h *ReportsHandler) totalMembershipsRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalMembershipsRevenue,
		w,
		r.Context(),
		"get total membership revenue request succeed!",
	)
}

func (h *ReportsHandler) totalActiveMembershipsRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalActiveMembershipsRevenue,
		w,
		r.Context(),
		"get total active membership revenue request succeed!",
	)
}

func (h *ReportsHandler) monthlyRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyRevenue,
		w,
		r.Context(),
		"get monthly revenue request succeed!",
	)
}

func (h *ReportsHandler) monthlyStoreRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyStoreRevenue,
		w,
		r.Context(),
		"get monthly store revenue request succeed!",
	)
}

func (h *ReportsHandler) monthlySessionsRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlySessionsRevenue,
		w,
		r.Context(),
		"get monthly sessions revenue request succeed!",
	)
}

func (h *ReportsHandler) monthlyMembershipsRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyMembershipsRevenue,
		w,
		r.Context(),
		"get monthly memberships revenue request succeed!",
	)
}

func (h *ReportsHandler) monthlyActiveMembershipsRevenue(
	w http.ResponseWriter,
	r *http.Request,
) {
	reportsResponse(
		h.service.monthlyActiveMembershipsRevenue,
		w,
		r.Context(),
		"get monthly active memberships revenue request succeed!",
	)
}

func (h *ReportsHandler) todayRevenue(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.todayRevenue,
		w,
		r.Context(),
		"get today revenue request succeed!",
	)
}

/*
 * sales
 */
func (h *ReportsHandler) totalSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalSales,
		w,
		r.Context(),
		"get total sales request ",
	)
}

func (h *ReportsHandler) totalStoreSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalStoreSales,
		w,
		r.Context(),
		"get total store sales request ",
	)
}

func (h *ReportsHandler) totalSessionsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalSessionsSales,
		w,
		r.Context(),
		"get total sessions sales request ",
	)
}

func (h *ReportsHandler) totalMembershipsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalMembershipsSales,
		w,
		r.Context(),
		"get total memberships sales request ",
	)
}

func (h *ReportsHandler) totalActiveMembershipsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.totalActiveMembershipsSales,
		w,
		r.Context(),
		"get total active memberships sales request ",
	)
}

func (h *ReportsHandler) monthlySales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlySales,
		w,
		r.Context(),
		"get monthly sales request ",
	)
}

func (h *ReportsHandler) monthlyStoreSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyStoreSales,
		w,
		r.Context(),
		"get monthly store sales request ",
	)
}

func (h *ReportsHandler) monthlySessionsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlySessionsSales,
		w,
		r.Context(),
		"get monthly sessions sales request ",
	)
}

func (h *ReportsHandler) monthlyMembershipsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyMembershipsSales,
		w,
		r.Context(),
		"get monthly memberships sales request ",
	)
}

func (h *ReportsHandler) monthlyActiveMembershipsSales(w http.ResponseWriter, r *http.Request) {
	reportsResponse(
		h.service.monthlyActiveMembershipsSales,
		w,
		r.Context(),
		"get monthly active memberships sales request ",
	)
}
