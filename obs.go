package obs

import (
	"context"
	"fmt"

	"github.com/bold-minds/obs/config"
	"github.com/bold-minds/obs/providers"
	"github.com/bold-minds/obs/sampling"
)

// Client represents the main observability client
type Client struct {
	config   config.Config
	provider providers.Provider
}

// New creates a new observability client with the given configuration
func New(cfg config.Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// Initialize sampling manager
	sampling.Init(cfg.Sampling)

	// Create provider (currently only Honeycomb)
	provider := providers.NewHoneycombProvider(cfg)

	return &Client{
		config:   cfg,
		provider: provider,
	}, nil
}

// NewFromEnv creates a new observability client from environment variables
func NewFromEnv() (*Client, error) {
	cfg, err := config.NewConfigFromEnv()
	if err != nil {
		return nil, fmt.Errorf("failed to load config from environment: %w", err)
	}

	return New(cfg)
}

// Init initializes the observability client and sets up tracing
func (c *Client) Init(ctx context.Context) error {
	return c.provider.Init(ctx)
}

// Shutdown gracefully shuts down the observability client
func (c *Client) Shutdown(ctx context.Context) error {
	return c.provider.Shutdown(ctx)
}

// Config returns the current configuration
func (c *Client) Config() config.Config {
	return c.config
}

// UpdateSamplingConfig updates the sampling configuration at runtime
func (c *Client) UpdateSamplingConfig(samplingConfig config.SamplingConfig) {
	c.config.Sampling = samplingConfig
	if sm := sampling.GetManager(); sm != nil {
		sm.UpdateConfig(samplingConfig)
	}
}

// Global client instance for convenience functions
var globalClient *Client

// Init initializes the global observability client with the given configuration
func Init(ctx context.Context, cfg config.Config) error {
	client, err := New(cfg)
	if err != nil {
		return err
	}

	if err := client.Init(ctx); err != nil {
		return err
	}

	globalClient = client
	return nil
}

// InitFromEnv initializes the global observability client from environment variables
func InitFromEnv(ctx context.Context) error {
	client, err := NewFromEnv()
	if err != nil {
		return err
	}

	if err := client.Init(ctx); err != nil {
		return err
	}

	globalClient = client
	return nil
}

// Shutdown gracefully shuts down the global observability client
func Shutdown(ctx context.Context) error {
	if globalClient == nil {
		return nil
	}
	return globalClient.Shutdown(ctx)
}

// GetClient returns the global client instance
func GetClient() *Client {
	return globalClient
}
