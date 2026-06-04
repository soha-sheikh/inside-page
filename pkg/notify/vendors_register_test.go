package notify

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegisterVendorProvidersOnlyWhenConfigured(t *testing.T) {
	reg := NewRegistry()
	reg.Register(NewLogProvider(ChannelEmail))
	reg.SetActive(ChannelEmail, "log")
	RegisterVendorProviders(reg)
	_, ok := reg.Get("sendgrid")
	require.False(t, ok)
}

func TestSendGridFromEnv(t *testing.T) {
	t.Setenv("SENDGRID_API_KEY", "k")
	t.Setenv("SENDGRID_FROM_EMAIL", "a@b.c")
	p, ok := SendGridFromEnv()
	require.True(t, ok)
	require.Equal(t, "sendgrid", p.Name())

	t.Setenv("SENDGRID_API_KEY", "")
	_, ok = SendGridFromEnv()
	require.False(t, ok)
}

func TestTwilioFromEnv(t *testing.T) {
	t.Setenv("TWILIO_ACCOUNT_SID", "AC")
	t.Setenv("TWILIO_AUTH_TOKEN", "tok")
	t.Setenv("TWILIO_FROM_NUMBER", "+1")
	p, ok := TwilioFromEnv()
	require.True(t, ok)
	require.Equal(t, "twilio", p.Name())

	t.Setenv("TWILIO_FROM_NUMBER", "")
	t.Setenv("TWILIO_MESSAGING_SERVICE_SID", "")
	_, ok = TwilioFromEnv()
	require.False(t, ok)
}
