package reports

import (
	"context"
	"log"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/jackc/pgx/v5/pgtype"
)

type ReportsService struct {
	cfg *config.ApiConfig
}

func NewReportService(cfg *config.ApiConfig) *ReportsService {
	return &ReportsService{
		cfg: cfg,
	}
}

/*
 * revenues
 */
func (s *ReportsService) totalRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetTotalRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalStoreRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetTotalStoreRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalSessionsRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetTotalSessionRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalMembershipsRevenue(ctx context.Context) (pgtype.Numeric, error) {
	log.Println(s.cfg.UserId)
	return s.cfg.Queries.GetTotalMembershipsRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalActiveMembershipsRevenue(ctx context.Context) (
	pgtype.Numeric,
	error,
) {
	return s.cfg.Queries.GetTotalActiveMembershipsRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetMonthlyRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyStoreRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetMonthlyStoreRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlySessionsRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetMonthlySessionRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyMembershipsRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetMonthlyMembershipsRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyActiveMembershipsRevenue(ctx context.Context) (
	pgtype.Numeric,
	error,
) {
	return s.cfg.Queries.GetMonthlyActiveMembershipsRevenue(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) todayRevenue(ctx context.Context) (pgtype.Numeric, error) {
	return s.cfg.Queries.GetTodayRevenue(ctx, int32(s.cfg.UserId))
}

/*
 * sales
 */
func (s *ReportsService) totalSales(ctx context.Context) (int32, error) {
	return s.cfg.Queries.GetTotalSales(ctx, int32(s.cfg.UserId))
}
func (s *ReportsService) totalStoreSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetTotalStoreSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalSessionsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetTotalSessionsSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalMembershipsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetTotalMembershipsSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) totalActiveMembershipsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetTotalActiveMembershipsSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlySales(ctx context.Context) (int32, error) {
	return s.cfg.Queries.GetMonthlySales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyStoreSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetMonthlyStoreSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlySessionsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetMonthlySessionsSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyMembershipsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetMonthlyMembershipsSales(ctx, int32(s.cfg.UserId))
}

func (s *ReportsService) monthlyActiveMembershipsSales(ctx context.Context) (int64, error) {
	return s.cfg.Queries.GetMonthlyActiveMembershipsSales(ctx, int32(s.cfg.UserId))
}
