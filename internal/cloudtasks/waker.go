// Package cloudtasks wakes the scheduler at a chosen time using Google Cloud
// Tasks.
//
// # When it is worth having
//
// A server that is always running finds parked work by polling, and needs none
// of this. A platform that stops idle servers (Cloud Run scaled to zero) has
// nobody left to poll. Cloud Tasks holds the timer outside and sends an HTTP
// request when it is due, which starts a server.
//
// Cloud Tasks is not Pub/Sub. Pub/Sub tells whoever is interested that
// something happened. A task asks one endpoint to do one thing, at a time you
// choose, and retries until it answers.
//
// The wake-up is only a hint. Delivered twice, early or not at all, the stored
// wake_at still decides what runs.
package cloudtasks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"cloud.google.com/go/cloudtasks/apiv2/cloudtaskspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TokenHeader carries the shared secret that the wake endpoint checks.
const TokenHeader = "X-Wake-Token"

// Waker creates one task per wake-up.
type Waker struct {
	Client *cloudtasks.Client
	// Queue is projects/P/locations/L/queues/Q.
	Queue string
	// URL receives the request.
	URL string
	// Token is sent in TokenHeader.
	Token string
	// ServiceAccount, if set, makes Cloud Tasks attach an identity token for it,
	// which the platform checks before the request reaches the application.
	ServiceAccount string
}

// Wake schedules a request for the given time.
//
// The task name is derived from the execution and the second it is due, so
// asking twice creates one task.
func (w *Waker) Wake(ctx context.Context, executionID string, at time.Time) error {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s@%d", executionID, at.Unix()))
	request := &cloudtaskspb.HttpRequest{
		Url: w.URL, HttpMethod: cloudtaskspb.HttpMethod_POST,
		Headers: map[string]string{TokenHeader: w.Token},
	}
	if w.ServiceAccount != "" {
		request.AuthorizationHeader = &cloudtaskspb.HttpRequest_OidcToken{
			OidcToken: &cloudtaskspb.OidcToken{ServiceAccountEmail: w.ServiceAccount},
		}
	}
	_, err := w.Client.CreateTask(ctx, &cloudtaskspb.CreateTaskRequest{
		Parent: w.Queue,
		Task: &cloudtaskspb.Task{
			Name:         w.Queue + "/tasks/wake-" + hex.EncodeToString(sum[:16]),
			ScheduleTime: timestamppb.New(at),
			MessageType:  &cloudtaskspb.Task_HttpRequest{HttpRequest: request},
		},
	})
	if status.Code(err) == codes.AlreadyExists {
		return nil
	}
	if err != nil {
		return fmt.Errorf("schedule wake-up: %w", err)
	}
	return nil
}
