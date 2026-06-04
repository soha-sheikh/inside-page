package payment

// RegisterVendorProviders adds gateway adapters when credentials are present.
func RegisterVendorProviders(reg *Registry) {
	if reg == nil {
		return
	}
	reg.Register(NewLogProvider())
	reg.Register(NewManualProvider())
	reg.Register(NewRazorpayProvider())
	reg.Register(NewStripeProvider())
	reg.Register(NewPayUProvider())
	reg.Register(NewPOSTerminalProvider())
}
