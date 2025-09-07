package demo

import "context"

// Service defines the interface for demo operations
type Service interface {
	GetDemoQueries(ctx context.Context) ([]*DemoQuery, error)
	ExecuteDemo(ctx context.Context, demo *DemoQuery) (*DemoResult, error)
}

// DemoQuery and DemoResult are defined in demo_generator.go