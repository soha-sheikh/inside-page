package notify

import (
	"fmt"

	n "ipd/pkg/notify"
)

// BuildRegistryFromConfig registers built-in providers and sets active/fallback per channel.
func BuildRegistryFromConfig(cfg n.WorkerConfig) (*n.Registry, error) {
	reg := n.NewRegistry()

	reg.Register(n.NewLogProvider(n.ChannelEmail))
	reg.Register(n.NewLogProvider(n.ChannelSMS))
	reg.Register(n.NewLogProvider(n.ChannelPush))
	reg.Register(n.NewNoopProvider(n.ChannelEmail))
	reg.Register(n.NewNoopProvider(n.ChannelSMS))
	reg.Register(n.NewNoopProvider(n.ChannelPush))

	if cfg.WebhookURL != "" {
		reg.Register(n.NewWebhookProvider(n.ChannelEmail, cfg.WebhookURL, cfg.WebhookSecret))
		reg.Register(n.NewWebhookProvider(n.ChannelSMS, cfg.WebhookURL, cfg.WebhookSecret))
		reg.Register(n.NewWebhookProvider(n.ChannelPush, cfg.WebhookURL, cfg.WebhookSecret))
	}

	n.RegisterVendorProviders(reg)

	reg.SetActive(n.ChannelEmail, cfg.EmailProvider)
	reg.SetActive(n.ChannelSMS, cfg.SMSProvider)
	reg.SetActive(n.ChannelPush, cfg.PushProvider)
	if cfg.FallbackEmail != "" {
		reg.SetFallback(n.ChannelEmail, cfg.FallbackEmail)
	}
	if cfg.FallbackSMS != "" {
		reg.SetFallback(n.ChannelSMS, cfg.FallbackSMS)
	}
	if cfg.FallbackPush != "" {
		reg.SetFallback(n.ChannelPush, cfg.FallbackPush)
	}

	for _, ch := range []n.Channel{n.ChannelEmail, n.ChannelSMS, n.ChannelPush} {
		if _, err := reg.Resolve(ch, ""); err != nil {
			return nil, fmt.Errorf("registry: %w", err)
		}
	}
	return reg, nil
}
