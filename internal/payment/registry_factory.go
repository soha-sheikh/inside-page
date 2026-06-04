package payment

import (
	"fmt"

	p "ipd/pkg/payment"
)

func BuildRegistryFromConfig(cfg p.WorkerConfig) (*p.Registry, error) {
	reg := p.NewRegistry()
	p.RegisterVendorProviders(reg)

	reg.SetActive(p.ChannelCash, cfg.ProviderCash)
	reg.SetActive(p.ChannelUPI, cfg.ProviderUPI)
	reg.SetActive(p.ChannelCard, cfg.ProviderCard)
	reg.SetActive(p.ChannelNetBanking, cfg.ProviderNetBanking)
	reg.SetActive(p.ChannelWallet, cfg.ProviderWallet)
	reg.SetActive(p.ChannelPOS, cfg.ProviderPOS)
	if cfg.FallbackUPI != "" {
		reg.SetFallback(p.ChannelUPI, cfg.FallbackUPI)
	}
	if cfg.FallbackCard != "" {
		reg.SetFallback(p.ChannelCard, cfg.FallbackCard)
	}

	for _, ch := range []p.Channel{
		p.ChannelCash, p.ChannelUPI, p.ChannelCard, p.ChannelNetBanking, p.ChannelWallet, p.ChannelPOS,
	} {
		if _, _, err := reg.Resolve(ch, ""); err != nil {
			return nil, fmt.Errorf("payment registry: %w", err)
		}
	}
	return reg, nil
}
