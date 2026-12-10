package reports

import (
	"context"

	"github.com/benianus/gymus-go/internal/config"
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
func (s *ReportsService) totalRevenue(ctx context.Context)                    {}
func (s *ReportsService) totalStoreRevenue(ctx context.Context)               {}
func (s *ReportsService) totalSessionsRevenue(ctx context.Context)            {}
func (s *ReportsService) totalMembershipsRevenue(ctx context.Context)         {}
func (s *ReportsService) totalActiveMembershipsRevenue(ctx context.Context)   {}
func (s *ReportsService) monthlyRevenue(ctx context.Context)                  {}
func (s *ReportsService) monthlyStoreRevenue(ctx context.Context)             {}
func (s *ReportsService) monthlySessionsRevenue(ctx context.Context)          {}
func (s *ReportsService) monthlyMembershipsRevenue(ctx context.Context)       {}
func (s *ReportsService) monthlyActiveMembershipsRevenue(ctx context.Context) {}
func (s *ReportsService) todayRevenue(ctx context.Context)                    {}

/*
 * sales
 */
func (s *ReportsService) totalSales(ctx context.Context)                    {}
func (s *ReportsService) totalStoreSales(ctx context.Context)               {}
func (s *ReportsService) totalSessionsSales(ctx context.Context)            {}
func (s *ReportsService) totalMembershipsSales(ctx context.Context)         {}
func (s *ReportsService) totalActiveMembershipsSales(ctx context.Context)   {}
func (s *ReportsService) monthlySales(ctx context.Context)                  {}
func (s *ReportsService) monthlyStoreSales(ctx context.Context)             {}
func (s *ReportsService) monthlySessionsSales(ctx context.Context)          {}
func (s *ReportsService) monthlyMembershipsSales(ctx context.Context)       {}
func (s *ReportsService) monthlyActiveMembershipsSales(ctx context.Context) {}
