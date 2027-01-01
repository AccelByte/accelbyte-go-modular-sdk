// Copyright (c) 2021 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

// Code generated. DO NOT EDIT.

package achievementclient

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-openapi/runtime"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"

	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/achievements"
	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/anonymization"
	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/global_achievements"
	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/platform_achievement"
	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/tags"
	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient/user_achievements"
	"github.com/AccelByte/accelbyte-go-modular-sdk/services-api/pkg/utils"
)

// Default justice achievement service HTTP client.
var Default = NewHTTPClient(nil)

const (
	// DefaultHost is the default Host
	// found in Meta (info) section of spec file
	DefaultHost string = "demo.accelbyte.io"
	// DefaultBasePath is the default BasePath
	// found in Meta (info) section of spec file
	DefaultBasePath string = "/"
)

type userAgentRoundTripper struct {
	userAgentFunc func() string
}

func (r *userAgentRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", r.userAgentFunc())
	return http.DefaultTransport.RoundTrip(req)
}

// DefaultSchemes are the default schemes found in Meta (info) section of spec file
var DefaultSchemes = []string{"https"}

// NewHTTPClient creates a new justice achievement service HTTP client,
// using the provided transport configuration options.
func NewHTTPClient(formats strfmt.Registry, opts ...TransportConfigOption) *JusticeAchievementService {
	cfg := DefaultTransportConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	// create transport and client
	transport := httptransport.New(cfg.Host, cfg.BasePath, cfg.Schemes)
	if cfg.UserAgentFunc != nil {
		transport.Transport = &userAgentRoundTripper{
			userAgentFunc: cfg.UserAgentFunc,
		}
	}

	utils.CustomTransportRuntime(transport)

	return New(transport, transport, formats)
}

// NewHTTPClientWithConfig creates a new justice achievement service HTTP client,
// using a customizable transport config.
//
// Deprecated: use NewHTTPClient with functional options instead.
func NewHTTPClientWithConfig(formats strfmt.Registry, cfg *TransportConfig) *JusticeAchievementService {
	if cfg == nil {
		return NewHTTPClient(formats)
	}

	return NewHTTPClient(
		formats,
		WithHost(cfg.Host),
		WithBasePath(cfg.BasePath),
		WithSchemes(cfg.Schemes),
		WithUserAgent(cfg.UserAgentFunc),
	)
}

// New creates a new justice achievement service client
func New(transport runtime.ClientTransport, runtime *httptransport.Runtime, formats strfmt.Registry) *JusticeAchievementService {
	// ensure nullable parameters have default
	if formats == nil {
		formats = strfmt.Default
	}

	cli := new(JusticeAchievementService)
	cli.Transport = transport
	cli.Runtime = runtime
	cli.Achievements = achievements.New(transport, formats)
	cli.Anonymization = anonymization.New(transport, formats)
	cli.GlobalAchievements = global_achievements.New(transport, formats)
	cli.PlatformAchievement = platform_achievement.New(transport, formats)
	cli.Tags = tags.New(transport, formats)
	cli.UserAchievements = user_achievements.New(transport, formats)

	return cli
}

func NewDateTime(t time.Time) strfmt.DateTime {
	return strfmt.DateTime(t)
}

func NewClientWithBasePath(url string, endpoint string) *JusticeAchievementService {
	schemes := []string{"http"}
	if strings.HasSuffix(url, ":443") {
		schemes = []string{"https"}
	}

	return NewHTTPClient(strfmt.Default, WithHost(url), WithBasePath(endpoint), WithSchemes(schemes))
}

// DefaultTransportConfig creates a TransportConfig with the
// default settings taken from the meta section of the spec file.
func DefaultTransportConfig() *TransportConfig {
	return &TransportConfig{
		Host:     DefaultHost,
		BasePath: DefaultBasePath,
		Schemes:  DefaultSchemes,
	}
}

// transportConfig contains the transport related info,
// found in the meta section of the spec file.
type TransportConfig struct {
	Host          string
	BasePath      string
	Schemes       []string
	UserAgentFunc func() string
}

// WithHost overrides the default host,
// provided by the meta section of the spec file.
//
// Deprecated: use the package-level WithHost function instead.
func (cfg *TransportConfig) WithHost(host string) *TransportConfig {
	cfg.Host = host
	return cfg
}

// WithBasePath overrides the default basePath,
// provided by the meta section of the spec file.
//
// Deprecated: use the package-level WithBasePath function instead.
func (cfg *TransportConfig) WithBasePath(basePath string) *TransportConfig {
	cfg.BasePath = basePath
	return cfg
}

// WithSchemes overrides the default schemes,
// provided by the meta section of the spec file.
//
// Deprecated: use the package-level WithSchemes function instead.
func (cfg *TransportConfig) WithSchemes(schemes []string) *TransportConfig {
	cfg.Schemes = schemes
	return cfg
}

// TransportConfigOption is a function that configures a transportConfig.
type TransportConfigOption func(*TransportConfig)

// WithHost overrides the default host,
// provided by the meta section of the spec file.
func WithHost(host string) TransportConfigOption {
	return TransportConfigOption(func(tc *TransportConfig) { tc.Host = host })
}

// WithBasePath overrides the default basePath,
// provided by the meta section of the spec file.
func WithBasePath(basePath string) TransportConfigOption {
	return TransportConfigOption(func(tc *TransportConfig) { tc.BasePath = basePath })
}

// WithSchemes overrides the default schemes,
// provided by the meta section of the spec file.
func WithSchemes(schemes []string) TransportConfigOption {
	return TransportConfigOption(func(tc *TransportConfig) { tc.Schemes = schemes })
}

// WithUserAgent overrides the default User-Agent,
// provided by the meta section of the spec file.
func WithUserAgent(userAgentFunc func() string) TransportConfigOption {
	return TransportConfigOption(func(tc *TransportConfig) {
		tc.UserAgentFunc = userAgentFunc
	})
}

// JusticeAchievementService is a client for justice achievement service
type JusticeAchievementService struct {
	Achievements achievements.ClientService

	Anonymization anonymization.ClientService

	GlobalAchievements global_achievements.ClientService

	PlatformAchievement platform_achievement.ClientService

	Tags tags.ClientService

	UserAchievements user_achievements.ClientService

	Runtime   *httptransport.Runtime
	Transport runtime.ClientTransport
}

// SetTransport changes the transport on the client and all its subresources
func (c *JusticeAchievementService) SetTransport(transport runtime.ClientTransport) {
	c.Transport = transport
	c.Achievements.SetTransport(transport)
	c.Anonymization.SetTransport(transport)
	c.GlobalAchievements.SetTransport(transport)
	c.PlatformAchievement.SetTransport(transport)
	c.Tags.SetTransport(transport)
	c.UserAchievements.SetTransport(transport)
}
