package payment

import (
	"context"
	"log"

	"github.com/google/uuid"

	p "ipd/pkg/payment"
	"ipd/internal/store"
	"ipd/internal/tenant"
)

// TenantResolver resolves tenant slug to ID for billing settlement.
type TenantResolver interface {
	ResolveBySlug(ctx context.Context, slug string) (tenant.Tenant, error)
}

// Settler posts successful gateway payments to the hospital billing ledger.
type Settler struct {
	platform *store.PlatformStore
	tenants  TenantResolver
}

func NewSettler(platform *store.PlatformStore, tenants TenantResolver) *Settler {
	return &Settler{platform: platform, tenants: tenants}
}

func (s *Settler) SettleFromIntent(ctx context.Context, intent p.Intent) error {
	if s == nil || s.platform == nil || intent.BillID == "" {
		return nil
	}
	if intent.Status != p.StatusSucceeded {
		return nil
	}
	t, err := s.tenants.ResolveBySlug(ctx, intent.TenantSlug)
	if err != nil {
		return err
	}
	hospitalID, err := uuid.Parse(intent.HospitalID)
	if err != nil {
		return err
	}
	billID, err := uuid.Parse(intent.BillID)
	if err != nil {
		return err
	}
	intentID, err := uuid.Parse(intent.ID)
	if err != nil {
		return err
	}
	method := billMethodForChannel(intent.Channel)
	if err := s.platform.RecordPaymentFromIntent(ctx, t.ID, hospitalID, billID, intentID, method, intent.AmountCents, nil); err != nil {
		log.Printf("[payment] bill settle intent=%s bill=%s: %v", intent.ID, intent.BillID, err)
		return err
	}
	return nil
}

func billMethodForChannel(ch p.Channel) string {
	switch ch {
	case p.ChannelCash:
		return "cash"
	case p.ChannelUPI:
		return "upi"
	case p.ChannelCard:
		return "card"
	case p.ChannelNetBanking:
		return "netbanking"
	case p.ChannelWallet:
		return "wallet"
	case p.ChannelPOS:
		return "pos"
	default:
		return "gateway"
	}
}
