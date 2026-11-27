package cloudtasks

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"cloud.google.com/go/cloudtasks/apiv2/cloudtaskspb"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// fake is a hand-written stand-in. There is no official local emulator, so this
// checks what we send, not how the real service behaves.
type fake struct {
	cloudtaskspb.UnimplementedCloudTasksServer
	mu    sync.Mutex
	tasks map[string]*cloudtaskspb.Task
}

func (f *fake) CreateTask(_ context.Context, r *cloudtaskspb.CreateTaskRequest) (*cloudtaskspb.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tasks[r.Task.Name]; ok {
		return nil, status.Error(codes.AlreadyExists, "exists")
	}
	f.tasks[r.Task.Name] = r.Task
	return r.Task, nil
}

func TestWake(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	backend := &fake{tasks: map[string]*cloudtaskspb.Task{}}
	server := grpc.NewServer()
	cloudtaskspb.RegisterCloudTasksServer(server, backend)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	client, err := cloudtasks.NewClient(ctx, option.WithEndpoint(listener.Addr().String()),
		option.WithoutAuthentication(), option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	w := &Waker{Client: client, Queue: "projects/p/locations/l/queues/q", URL: "https://x/hooks/wake",
		Token: "secret", ServiceAccount: "sa@p.iam.gserviceaccount.com"}

	at := time.Unix(2_000_000_000, 0)
	for range 2 { // the second call is a harmless duplicate
		if err := w.Wake(ctx, "ex-1", at); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Wake(ctx, "ex-2", at); err != nil {
		t.Fatal(err)
	}
	if len(backend.tasks) != 2 {
		t.Fatalf("%d tasks", len(backend.tasks))
	}
	for _, task := range backend.tasks {
		request := task.GetHttpRequest()
		if !task.ScheduleTime.AsTime().Equal(at) || request.Url != w.URL || request.Headers[TokenHeader] != "secret" ||
			request.GetOidcToken().GetServiceAccountEmail() != w.ServiceAccount {
			t.Fatalf("%v", task)
		}
	}
}
