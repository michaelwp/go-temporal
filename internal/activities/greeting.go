package activities

import (
	"context"
	"fmt"
)

// FormatGreetingActivity formats a greeting message
func FormatGreetingActivity(ctx context.Context, name string) (string, error) {
	return fmt.Sprintf("Hello, %s! Welcome to Temporal!", name), nil
}