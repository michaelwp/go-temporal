package main

import (
	"log"

	"github.com/michaelwp/go-temporal-example/internal/activities"
	"github.com/michaelwp/go-temporal-example/internal/workflows"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Create the client object just once per process
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create Temporal client", err)
	}
	defer c.Close()

	// Create worker
	w := worker.New(c, "greeting-task-queue", worker.Options{})

	// Register workflows and activities
	w.RegisterWorkflow(workflows.GreetingWorkflow)
	w.RegisterActivity(activities.FormatGreetingActivity)

	// Start listening to the Task Queue
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}