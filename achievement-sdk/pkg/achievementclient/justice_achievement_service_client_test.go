// Copyright (c) 2021 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

// Code generated. DO NOT EDIT.
package achievementclient_test

import (
	"testing"
	"time"

	"github.com/AccelByte/accelbyte-go-modular-sdk/achievement-sdk/pkg/achievementclient"
	"github.com/go-openapi/strfmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultTransportConfig(t *testing.T) {
	cfg := achievementclient.DefaultTransportConfig()

	require.NotNil(t, cfg)
	assert.Equal(t, "demo.accelbyte.io", cfg.Host)
	assert.Equal(t, "/", cfg.BasePath)
	assert.Equal(t, []string{"https"}, cfg.Schemes)
	assert.Nil(t, cfg.UserAgentFunc)
}

func TestTransportConfig_DeprecatedMethods(t *testing.T) {
	t.Run("WithHost", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()

		result := cfg.WithHost("demo.accelbyte.io")

		assert.Same(t, cfg, result)
		assert.Equal(t, "demo.accelbyte.io", cfg.Host)
	})

	t.Run("WithBasePath", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()

		result := cfg.WithBasePath("/api/v1")

		assert.Same(t, cfg, result)
		assert.Equal(t, "/api/v1", cfg.BasePath)
	})

	t.Run("WithSchemes", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()

		result := cfg.WithSchemes([]string{"http"})

		assert.Same(t, cfg, result)
		assert.Equal(t, []string{"http"}, cfg.Schemes)
	})
}

func TestTransportConfigOptions(t *testing.T) {
	t.Run("WithHost", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()
		achievementclient.WithHost("demo.accelbyte.io")(cfg)
		assert.Equal(t, "demo.accelbyte.io", cfg.Host)
	})

	t.Run("WithBasePath", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()
		achievementclient.WithBasePath("/api/v1")(cfg)
		assert.Equal(t, "/api/v1", cfg.BasePath)
	})

	t.Run("WithSchemes", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()
		achievementclient.WithSchemes([]string{"http"})(cfg)
		assert.Equal(t, []string{"http"}, cfg.Schemes)
	})

	t.Run("WithUserAgent", func(t *testing.T) {
		cfg := achievementclient.DefaultTransportConfig()

		userAgent := func() string { return "test-agent" }
		achievementclient.WithUserAgent(userAgent)(cfg)

		require.NotNil(t, cfg.UserAgentFunc)
		assert.Equal(t, "test-agent", cfg.UserAgentFunc())
	})
}

func TestNewHTTPClient(t *testing.T) {
	t.Run("default configuration", func(t *testing.T) {
		client := achievementclient.NewHTTPClient(strfmt.Default)

		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
		require.NotNil(t, client.Runtime)
		require.NotNil(t, client.Achievements)
		require.NotNil(t, client.Anonymization)
		require.NotNil(t, client.GlobalAchievements)
		require.NotNil(t, client.PlatformAchievement)
		require.NotNil(t, client.Tags)
		require.NotNil(t, client.UserAchievements)
	})

	t.Run("with options", func(t *testing.T) {
		client := achievementclient.NewHTTPClient(
			strfmt.Default,
			achievementclient.WithHost("demo.accelbyte.io"),
			achievementclient.WithBasePath("/api/v1"),
			achievementclient.WithSchemes([]string{"https"}),
		)

		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
	})

	t.Run("with user agent", func(t *testing.T) {
		client := achievementclient.NewHTTPClient(
			strfmt.Default,
			achievementclient.WithHost("demo.accelbyte.io"),
			achievementclient.WithUserAgent(func() string { return "test-agent" }),
		)

		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
	})
}

func TestNewHTTPClientWithConfig(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		client := achievementclient.NewHTTPClientWithConfig(strfmt.Default, nil)
		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
	})

	t.Run("custom config", func(t *testing.T) {
		cfg := &achievementclient.TransportConfig{
			Host:          "demo.accelbyte.io",
			BasePath:      "/api/v1",
			Schemes:       []string{"https"},
			UserAgentFunc: func() string { return "test-agent" },
		}

		client := achievementclient.NewHTTPClientWithConfig(strfmt.Default, cfg)
		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
		require.NotNil(t, client.Runtime)
	})
}

func TestNewDateTime(t *testing.T) {
	now := time.Now()
	result := achievementclient.NewDateTime(now)
	assert.Equal(t, strfmt.DateTime(now), result)
}

func TestNewClientWithBasePath(t *testing.T) {
	t.Run("http", func(t *testing.T) {
		client := achievementclient.NewClientWithBasePath("localhost:8080", "/api/v1")
		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
	})

	t.Run("https", func(t *testing.T) {
		client := achievementclient.NewClientWithBasePath("demo.accelbyte.io:443", "/api/v1")
		require.NotNil(t, client)
		require.NotNil(t, client.Transport)
	})
}
