package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func main() {
	var wg sync.WaitGroup
	ready := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		startWorker(ready)
	}()

	// Wait for worker to be ready
	<-ready
	startClient()

	// Graceful shutdown would go here
}

func startWorker(ready chan struct{}) {
	c, err := client.NewClient(client.Options{
		HostPort: "127.0.0.1:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create Client", err.Error())
	}
	defer c.Close()

	w := worker.New(c, "GREETING_TASK_QUEUE", worker.Options{})
	w.RegisterWorkflow(GreetingWorkflow)
	w.RegisterActivity(SayHelloActivity)

	log.Println("Worker started")
	close(ready) // Signal that worker is ready

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Worker failed", err)
	}
}

//--Workflow Creation--//

func GreetingWorkflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)
	var result string

	err := workflow.ExecuteActivity(ctx, SayHelloActivity, name).Get(ctx, &result)
	if err != nil {
		return "", err
	}
	return result, nil
}

// ---------------- Activity ----------------
func SayHelloActivity(ctx context.Context, name string) (string, error) {
	msg := fmt.Sprintf("Hello %s", name)
	fmt.Println(msg)
	return msg, nil
}

// ---------------- Client ----------------

func startClient() {
	c, err := client.NewClient(client.Options{
		HostPort: "127.0.0.1:7233",
	})

	if err != nil {
		log.Fatalln("Unable to create Client", err.Error())
	}
	defer c.Close()

	options := client.StartWorkflowOptions{
		ID:        "greeting-workflow",
		TaskQueue: "GREETING_TASK_QUEUE",
	}

	we, err := c.ExecuteWorkflow(context.Background(), options, GreetingWorkflow, "Ashok")
	if err != nil {
		log.Fatalln("Unable to execute workflow", err.Error())
	}

	var result string

	if err := we.Get(context.Background(), &result); err != nil {
		log.Fatalln("Unable to get workflow result", err)
	}
	fmt.Println("Workflow result:", result)
}
