package payment

import (
	"context"
	"fmt"
	"sync"
)

// Provider creates or confirms a payment at an external gateway or device.
type Provider interface {
	Name() string
	// Channels returns rails this adapter handles (one provider may support several).
	Channels() []Channel
	Create(ctx context.Context, req ProviderRequest) (ProviderResult, error)
	// Confirm optional second step (POS/UPI reference entry). Default: not supported.
	Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error)
}

// Registry maps channel (+ optional override) to provider implementations.
type Registry struct {
	mu       sync.RWMutex
	byName   map[string]Provider
	active   map[Channel]string
	fallback map[Channel]string
}

func NewRegistry() *Registry {
	return &Registry{
		byName:   make(map[string]Provider),
		active:   make(map[Channel]string),
		fallback: make(map[Channel]string),
	}
}

func (r *Registry) Register(p Provider) {
	if p == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byName[p.Name()] = p
}

func (r *Registry) SetActive(channel Channel, providerName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active[channel] = providerName
}

func (r *Registry) SetFallback(channel Channel, providerName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fallback[channel] = providerName
}

func (r *Registry) Resolve(channel Channel, overrideName string) (Provider, string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if overrideName != "" {
		p, ok := r.byName[overrideName]
		if !ok {
			return nil, "", fmt.Errorf("payment: unknown provider %q", overrideName)
		}
		if !channelSupported(p, channel) {
			return nil, "", fmt.Errorf("payment: provider %q does not support channel %s", overrideName, channel)
		}
		return p, overrideName, nil
	}
	name := r.active[channel]
	if name == "" {
		return nil, "", fmt.Errorf("payment: no active provider for channel %s", channel)
	}
	p, ok := r.byName[name]
	if !ok {
		return nil, "", fmt.Errorf("payment: active provider %q not registered", name)
	}
	return p, name, nil
}

func (r *Registry) ResolveWithFallback(channel Channel, overrideName string) (Provider, string, error) {
	p, name, err := r.Resolve(channel, overrideName)
	if err == nil {
		return p, name, nil
	}
	r.mu.RLock()
	fb := r.fallback[channel]
	r.mu.RUnlock()
	if fb == "" {
		return nil, "", err
	}
	p, ok := r.Get(fb)
	if !ok {
		return nil, "", fmt.Errorf("payment: fallback provider %q not registered", fb)
	}
	if !channelSupported(p, channel) {
		return nil, "", fmt.Errorf("payment: fallback provider %q channel mismatch", fb)
	}
	return p, fb, nil
}

func (r *Registry) Get(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byName[name]
	return p, ok
}

func channelSupported(p Provider, ch Channel) bool {
	for _, c := range p.Channels() {
		if c == ch {
			return true
		}
	}
	return false
}
