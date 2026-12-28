package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestTaskCompletionCancelsAndWaitsForOtherTasks(t *testing.T) {
	for _, firstError := range []error{nil, errors.New("task failed")} {
		name := "success"

		if firstError != nil {
			name = "failure"
		}

		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				application := &App{}
				release := make(chan struct{})
				canceled := make(chan struct{})
				done := make(chan error, 1)
				shutdownError := errors.New("flush failed")

				go func() {
					done <- application.runTasks(
						context.Background(),
						time.Second,
						func(context.Context) error {
							return firstError
						},
						func(ctx context.Context) error {
							<-ctx.Done()

							return shutdownError
						},
						func(ctx context.Context) error {
							<-ctx.Done()
							close(canceled)
							<-release

							return nil
						},
					)
				}()

				synctest.Wait()

				select {
				case <-canceled:
				default:
					t.Fatal("remaining tasks were not canceled")
				}

				select {
				case err := <-done:
					t.Fatalf("returned before the last task completed: %v", err)
				default:
				}

				close(release)

				err := <-done

				if firstError != nil && !errors.Is(err, firstError) {
					t.Fatalf("lost initial error: %v", err)
				}

				if !errors.Is(err, shutdownError) {
					t.Fatalf("lost shutdown error: %v", err)
				}
			})
		})
	}
}

func TestContextCancellationWaitsForAllTasks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		application := &App{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		done := make(chan error, 1)
		completed := make(chan struct{}, 5)
		tasks := make([]func(context.Context) error, 5)

		for index := range tasks {
			tasks[index] = func(ctx context.Context) error {
				<-ctx.Done()
				time.Sleep(100 * time.Millisecond)
				completed <- struct{}{}

				return nil
			}
		}

		go func() {
			done <- application.runTasks(ctx, time.Second, tasks...)
		}()

		synctest.Wait()
		cancel()

		if err := <-done; err != nil {
			t.Fatalf("unexpected shutdown error: %v", err)
		}

		if len(completed) != len(tasks) {
			t.Fatalf("only %d of %d tasks completed", len(completed), len(tasks))
		}
	})
}

func TestShutdownTimeoutPreservesTaskError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		application := &App{}
		release := make(chan struct{})
		defer close(release)

		taskError := errors.New("task failed")
		started := time.Now()

		err := application.runTasks(
			context.Background(),
			time.Second,
			func(context.Context) error {
				return taskError
			},
			func(context.Context) error {
				<-release

				return nil
			},
		)

		if time.Since(started) != time.Second {
			t.Fatalf("unexpected shutdown duration: %s", time.Since(started))
		}

		if !errors.Is(err, taskError) || !strings.Contains(err.Error(), "shutdown timed out") {
			t.Fatalf("expected task error and timeout, got: %v", err)
		}
	})
}

func TestNoTasksReturnsImmediately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		application := &App{}

		if err := application.runTasks(context.Background(), time.Second); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
