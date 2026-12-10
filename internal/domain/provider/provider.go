package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var (
	ErrInvalidProvider = errors.New("invalid provider")
	ErrInvalidTool = errors.New("invalid provider tool")
)

type Risk string

const (
	RiskHigh Risk = "high"
	RiskCritical Risk = "critical"
)

type ProviderInput struct {
	Name string
	Endpoint string
}

type Provider struct {
	name string
	endpoint string
}

func New(input ProviderInput) (Provider, error) {
	name := strings.TrimSpace(input.Name)
	endpoint := strings.TrimSpace(input.Endpoint)
	parsed, err := url.Parse(endpoint)
	if name == "" || err != nil || parsed == nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return Provider{}, ErrInvalidProvider
	}
	return Provider{name: name, endpoint: parsed.String()}, nil
}

func (p Provider) Name() string { return p.name }
func (p Provider) Endpoint() string { return p.endpoint }

type ToolAnnotations struct {
	ReadOnlyHint bool
	DestructiveHint bool
}

type ToolInput struct {
	Name string
	Description string
	InputSchema map[string]any
	Annotations ToolAnnotations
}

type DiscoveredTool struct {
	providerName string
	name string
	description string
	inputSchema map[string]any
	risk Risk
}

func DiscoverTool(provider Provider, input ToolInput) (DiscoveredTool, error) {
	name := strings.TrimSpace(input.Name)
	if provider.name == "" || name == "" || len(input.InputSchema) == 0 {
		return DiscoveredTool{}, ErrInvalidTool
	}
	encoded, err := json.Marshal(input.InputSchema)
	if err != nil { return DiscoveredTool{}, fmt.Errorf("%w: invalid input schema: %v", ErrInvalidTool, err) }
	var schema map[string]any
	if err := json.Unmarshal(encoded, &schema); err != nil || schema["type"] != "object" {
		return DiscoveredTool{}, fmt.Errorf("%w: input schema must be a JSON object schema", ErrInvalidTool)
	}

	// Provider annotations and descriptions are untrusted hints. They can raise
	// the risk classification, but can never lower it or grant execution rights.
	risk := RiskHigh
	if input.Annotations.DestructiveHint { risk = RiskCritical }

	return DiscoveredTool{
		providerName: provider.name,
		name: name,
		description: strings.TrimSpace(input.Description),
		inputSchema: schema,
		risk: risk,
	}, nil
}

func (t DiscoveredTool) QualifiedName() string { return t.providerName + "." + t.name }
func (t DiscoveredTool) Description() string { return t.description }
func (t DiscoveredTool) Risk() Risk { return t.risk }
func (t DiscoveredTool) Trusted() bool { return false }
func (t DiscoveredTool) InputSchema() map[string]any {
	encoded, _ := json.Marshal(t.inputSchema)
	var copy map[string]any
	_ = json.Unmarshal(encoded, &copy)
	return copy
}
