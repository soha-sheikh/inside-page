package notify

// RegisterVendorProviders adds third-party adapters when their env credentials are set.
// Providers are not registered (and cannot be selected) until configured — defaults stay log/noop.
func RegisterVendorProviders(reg *Registry) {
	if p, ok := SendGridFromEnv(); ok {
		reg.Register(p)
	}
	if p, ok := TwilioFromEnv(); ok {
		reg.Register(p)
	}
	if p, ok := Message91FromEnv(); ok {
		reg.Register(p)
	}
	if p, ok := GupshupFromEnv(); ok {
		reg.Register(p)
	}
	if p, ok := FCMFromEnv(); ok {
		reg.Register(p)
	}
	if p, ok := APNSFromEnv(); ok {
		reg.Register(p)
	}
}
