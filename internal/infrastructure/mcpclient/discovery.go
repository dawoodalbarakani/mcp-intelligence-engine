package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/dawoodalbarakani/mcp-intelligence-engine/internal/domain/provider"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	requestTimeout = 20 * time.Second
	maxDiscoveredTools = 1000
	maxToolPages = 100
	maxEventBytes = 1 << 20
)

type IPResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

type contextDialer func(context.Context, string, string) (net.Conn, error)

type dnsResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

// Discover connects to a provider over MCP Streamable HTTP and reads only its
// tools/list catalogue. It never invokes provider tools.
func Discover(ctx context.Context, source provider.Provider) ([]provider.DiscoveredTool, error) {
	return discoverWithResolver(ctx, source, net.DefaultResolver)
}

func discoverWithResolver(ctx context.Context, source provider.Provider, resolver IPResolver) ([]provider.DiscoveredTool, error) {
	if source.Name() == "" || source.Endpoint() == "" || resolver == nil {
		return nil, errors.New("valid provider and resolver are required")
	}
	parsed, err := url.Parse(source.Endpoint())
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return nil, errors.New("provider endpoint must be an HTTPS URL without user information")
	}

	httpClient := newSafeHTTPClient(resolver)
	client := mcp.NewClient(&mcp.Implementation{Name: "momken-mcp-intelligence-engine", Version: "0.3.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint: parsed.String(), HTTPClient: httpClient,
		DisableStandaloneSSE: true, MaxRetries: -1, MaxEventSize: maxEventBytes,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to MCP provider: %w", err)
	}
	defer session.Close()

	discovered := make([]provider.DiscoveredTool, 0)
	cursor := ""
	seenCursors := make(map[string]struct{})
	for page := 0; page < maxToolPages; page++ {
		params := &mcp.ListToolsParams{}
		if cursor != "" { params.Cursor = cursor }
		result, err := session.ListTools(ctx, params)
		if err != nil { return nil, fmt.Errorf("list tools from MCP provider: %w", err) }
		if result == nil { return nil, errors.New("MCP provider returned an empty tools/list result") }

		for _, remoteTool := range result.Tools {
			if remoteTool == nil { continue }
			schemaBytes, err := json.Marshal(remoteTool.InputSchema)
			if err != nil { return nil, fmt.Errorf("encode input schema for tool %q: %w", remoteTool.Name, err) }
			var schema map[string]any
			if err := json.Unmarshal(schemaBytes, &schema); err != nil {
				return nil, fmt.Errorf("decode input schema for tool %q: %w", remoteTool.Name, err)
			}
			annotations := provider.ToolAnnotations{}
			if remoteTool.Annotations != nil {
				annotations.ReadOnlyHint = remoteTool.Annotations.ReadOnlyHint
				annotations.DestructiveHint = remoteTool.Annotations.DestructiveHint != nil && *remoteTool.Annotations.DestructiveHint
			}
			item, err := provider.DiscoverTool(source, provider.ToolInput{
				Name: remoteTool.Name, Description: remoteTool.Description,
				InputSchema: schema, Annotations: annotations,
			})
			if err != nil { return nil, fmt.Errorf("validate discovered tool: %w", err) }
			discovered = append(discovered, item)
			if len(discovered) > maxDiscoveredTools {
				return nil, fmt.Errorf("provider tool catalogue exceeds limit of %d", maxDiscoveredTools)
			}
		}

		if result.NextCursor == "" { return discovered, nil }
		if _, exists := seenCursors[result.NextCursor]; exists {
			return nil, errors.New("MCP provider repeated a pagination cursor")
		}
		seenCursors[result.NextCursor] = struct{}{}
		cursor = result.NextCursor
	}
	return nil, fmt.Errorf("provider tool catalogue exceeds %d pages", maxToolPages)
}

func newSafeHTTPClient(resolver IPResolver) *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return safeDialContext(ctx, resolver, dialer.DialContext, network, address)
		},
		TLSHandshakeTimeout: 5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		IdleConnTimeout: 30 * time.Second,
		MaxIdleConns: 8,
		MaxIdleConnsPerHost: 2,
		MaxConnsPerHost: 4,
	}
	return &http.Client{
		Transport: transport,
		Timeout: requestTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return errors.New("redirects are disabled for external MCP providers")
		},
	}
}

func safeDialContext(ctx context.Context, resolver dnsResolver, dial contextDialer, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil { return nil, fmt.Errorf("invalid provider network address: %w", err) }
	if strings.TrimSpace(host) == "" { return nil, errors.New("provider host is required") }
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 { return nil, errors.New("provider port must be between 1 and 65535") }
	if network != "tcp" && network != "tcp4" && network != "tcp6" { return nil, errors.New("unsupported provider network") }

	resolved, err := resolver.LookupIPAddr(ctx, host)
	if err != nil { return nil, fmt.Errorf("resolve provider host: %w", err) }
	if len(resolved) == 0 { return nil, errors.New("provider host resolved to no addresses") }
	for _, candidate := range resolved {
		if !isPublicAddress(candidate.IP) {
			return nil, fmt.Errorf("provider host resolved to a non-public IP address")
		}
	}

	var lastErr error
	for _, candidate := range resolved {
		conn, err := dial(ctx, network, net.JoinHostPort(candidate.IP.String(), port))
		if err == nil { return conn, nil }
		lastErr = err
	}
	return nil, fmt.Errorf("connect to resolved provider address: %w", lastErr)
}

var blockedSpecialPurposePrefixes = func() []netip.Prefix {
	ranges := []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24",
		"192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24",
		"240.0.0.0/4", "2001:db8::/32", "2001::/23",
	}
	prefixes := make([]netip.Prefix, 0, len(ranges))
	for _, value := range ranges {
		prefix, err := netip.ParsePrefix(value)
		if err == nil { prefixes = append(prefixes, prefix) }
	}
	return prefixes
}()

func isPublicAddress(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	address, ok := netip.ParseAddr(ip.String())
	if !ok { return false }
	address = address.Unmap()
	for _, prefix := range blockedSpecialPurposePrefixes {
		if prefix.Contains(address) { return false }
	}
	return true
}
