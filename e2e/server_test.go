package e2e

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var (
	serverBuild  sync.Once
	serverBinary string
	serverErr    error
)

// buildServer builds the server once per test run. Set FLOWFORGE_SERVER_BIN to
// test another implementation, such as your own port.
func buildServer(t *testing.T) string {
	t.Helper()
	if custom := os.Getenv("FLOWFORGE_SERVER_BIN"); custom != "" {
		return custom
	}
	serverBuild.Do(func() {
		dir, err := os.MkdirTemp("", "flowforge-server-")
		if err != nil {
			serverErr = err
			return
		}
		serverBinary = filepath.Join(dir, "flowforge-server")
		out, err := exec.Command("go", "build", "-o", serverBinary, "../cmd/flowforge-server").CombinedOutput()
		if err != nil {
			serverErr = err
			os.Stderr.Write(out)
		}
	})
	if serverErr != nil {
		t.Fatal(serverErr)
	}
	return serverBinary
}

type server struct {
	t   *testing.T
	url string
	// internalURL is the workers' API, if the server was given an address for it.
	internalURL string
	cmd         *exec.Cmd
	logs        *lockedBuffer
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// startServer runs the server on a free port and waits until it is listening.
// env entries are NAME=value pairs added to its environment.
func startServer(t *testing.T, databaseURL string, env ...string) *server {
	t.Helper()
	cmd := exec.Command(buildServer(t))
	cmd.Env = append(os.Environ(),
		"FLOWFORGE_DATABASE_URL="+databaseURL, "FLOWFORGE_LISTEN=127.0.0.1:0",
		// Tests run open unless they pass tokens in env, which comes later in the
		// list and therefore wins.
		"FLOWFORGE_AUTH=disabled", "FLOWFORGE_API_TOKENS=", "FLOWFORGE_RATE_LIMIT=off",
		"FLOWFORGE_SERVICE_AUTH=disabled", "FLOWFORGE_SERVICE_KEYS=")
	cmd.Env = append(cmd.Env, env...) // later entries win
	logs := &lockedBuffer{}
	cmd.Stderr = logs
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	s := &server{t: t, cmd: cmd, logs: logs}
	t.Cleanup(func() {
		s.kill()
		if t.Failed() {
			t.Logf("server logs:\n%s", logs.String())
		}
	})

	lines := bufio.NewScanner(stdout)
	if !lines.Scan() {
		_ = cmd.Wait()
		t.Fatalf("server did not start:\n%s", logs.String())
	}
	address, ok := strings.CutPrefix(lines.Text(), "listening on ")
	if !ok {
		t.Fatalf("unexpected first line %q", lines.Text())
	}
	s.url = "http://" + address
	if slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "FLOWFORGE_INTERNAL_LISTEN=") }) {
		if !lines.Scan() {
			t.Fatalf("no internal address:\n%s", logs.String())
		}
		internal, ok := strings.CutPrefix(lines.Text(), "internal listening on ")
		if !ok {
			t.Fatalf("unexpected line %q", lines.Text())
		}
		s.internalURL = "http://" + internal
	}
	go func() { _, _ = io.Copy(io.Discard, stdout) }()
	return s
}

func (s *server) kill() {
	if s.cmd.ProcessState == nil {
		_ = s.cmd.Process.Kill()
		_ = s.cmd.Wait()
	}
}

// stop asks the server to shut down and returns its exit code.
func (s *server) stop() int {
	s.t.Helper()
	if err := s.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		s.t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = s.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		s.t.Fatal("server ignored SIGTERM")
	}
	return s.cmd.ProcessState.ExitCode()
}

type response struct {
	status int
	header http.Header
	body   string
}

// send makes a request. headers are name, value pairs. A body is sent as JSON.
func (s *server) send(method, path, body string, headers ...string) response {
	s.t.Helper()
	req, err := http.NewRequest(method, s.url+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return response{res.StatusCode, res.Header, string(data)}
}

// expect checks the status and decodes the body into out, if out is not nil.
func (s *server) expect(r response, status int, out any) {
	s.t.Helper()
	if r.status != status {
		s.t.Fatalf("status %d, want %d: %s", r.status, status, r.body)
	}
	if out != nil {
		if err := json.Unmarshal([]byte(r.body), out); err != nil {
			s.t.Fatalf("decode %q: %v", r.body, err)
		}
	}
}

// expectError checks the error contract: the status and the machine-readable
// code, plus fragments of the human-readable message.
func (s *server) expectError(r response, status int, code string, fragments ...string) {
	s.t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	s.expect(r, status, &body)
	if body.Error.Code != code {
		s.t.Fatalf("code %q, want %q: %s", body.Error.Code, code, r.body)
	}
	for _, f := range fragments {
		if !strings.Contains(body.Error.Message, f) {
			s.t.Fatalf("message %q lacks %q", body.Error.Message, f)
		}
	}
}

func (sp spec) json(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(sp)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// freeAddress reserves a loopback port for a process that must keep the same
// address across restarts. Another program could take it in between.
func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}
