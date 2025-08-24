package workflows

import (
	"log"
	"time"

	"github.com/michaelwp/go-temporal-example/internal/activities"
	"go.temporal.io/sdk/workflow"
)

// GreetingWorkflow is a simple workflow that takes a name and returns a greeting
func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	log.Println("GreetingWorkflow", "name", name)

	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	}
	ctx = workflow.WithActivityOptions(ctx, options)

	var result string
	err := workflow.ExecuteActivity(ctx, activities.FormatGreetingActivity, name).Get(ctx, &result)
	if err != nil {
		return "", err
	}

	return result, nil
}
