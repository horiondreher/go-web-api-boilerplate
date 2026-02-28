package ports

import (
	"context"

	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

type MerchantAdminPort interface {
	CreateMerchant(ctx context.Context, merchant NewMerchant) (pgsqlc.CreateMerchantRow, *domainerr.DomainError)
	CreateBranch(ctx context.Context, branch NewBranch) (pgsqlc.CreateBranchRow, *domainerr.DomainError)
	CreateArea(ctx context.Context, area NewArea) (pgsqlc.CreateAreaRow, *domainerr.DomainError)
	CreateZone(ctx context.Context, zone NewZone) (pgsqlc.CreateZoneRow, *domainerr.DomainError)
	AssignBranchServiceZones(ctx context.Context, assignment AssignBranchZones) *domainerr.DomainError
	CreateDeliveryArea(ctx context.Context, area NewDeliveryArea) (pgsqlc.CreateDeliveryAreaRow, *domainerr.DomainError)
	CreateVATRule(ctx context.Context, rule NewVATRule) (pgsqlc.CreateVATRuleRow, *domainerr.DomainError)
	CreateSubscription(ctx context.Context, subscription NewSubscription) (pgsqlc.CreateSubscriptionRow, *domainerr.DomainError)
	ResolveMerchantContext(ctx context.Context, domain string) (MerchantContext, *domainerr.DomainError)
}
