package notify

import (
	"context"
	"fmt"
	"sync"
)

// Provider sends a notification on a single channel (email, sms, or push).
// Implementations must be safe for concurrent use.
type Provider interface {
	Name() string
	Channel() Channel
	Send(ctx context.Context, msg OutboundMessage) (SendResult, error)
}

// Registry resolves the active provider per channel. Providers are registered by name;
// configuration selects which name is active for each channel (hot-swappable via env reload on restart).
type Registry struct {
	mu       sync.RWMutex
	byName   map[string]Provider
	active   map[Channel]string
	fallback map[Channel]string // optional secondary on primary failure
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

func (r *Registry) Get(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byName[name]
	return p, ok
}

// Resolve returns the provider for a message: explicit override, else active for channel.
func (r *Registry) Resolve(channel Channel, overrideName string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if overrideName != "" {
		p, ok := r.byName[overrideName]
		if !ok {
			return nil, fmt.Errorf("notify: unknown provider %q", overrideName)
		}
		if p.Channel() != channel {
			return nil, fmt.Errorf("notify: provider %q is %s, need %s", overrideName, p.Channel(), channel)
		}
		return p, nil
	}
	name := r.active[channel]
	if name == "" {
		return nil, fmt.Errorf("notify: no active provider for channel %s", channel)
	}
	p, ok := r.byName[name]
	if !ok {
		return nil, fmt.Errorf("notify: active provider %q not registered", name)
	}
	return p, nil
}

// ResolveWithFallback tries active then optional fallback provider.
func (r *Registry) ResolveWithFallback(channel Channel, overrideName string) (Provider, string, error) {
	if overrideName != "" {
		p, err := r.Resolve(channel, overrideName)
		return p, overrideName, err
	}
	p, err := r.Resolve(channel, "")
	if err == nil {
		r.mu.RLock()
		name := r.active[channel]
		r.mu.RUnlock()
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
		return nil, "", fmt.Errorf("notify: fallback provider %q not registered", fb)
	}
	if p.Channel() != channel {
		return nil, "", fmt.Errorf("notify: fallback provider %q channel mismatch", fb)
	}
	return p, fb, nil
}
