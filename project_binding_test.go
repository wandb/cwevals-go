package cwevals_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	cwevals "github.com/wandb/cwevals-go"
	"github.com/wandb/cwevals-go/option"
)

type projectBindingDoer func(*http.Request) (*http.Response, error)

func (d projectBindingDoer) Do(request *http.Request) (*http.Response, error) {
	return d(request)
}

func TestProjectBindingIsSharedByConcurrentWritesOnlyWithinAClient(t *testing.T) {
	const resolvePath = "/prefix/v1/namespaces/wandb/projects/resolve"
	const originalPath = "/prefix/v1/namespaces/wandb/scopes/original/datasets"
	const replacementPath = "/prefix/v1/namespaces/wandb/scopes/replacement/datasets"
	var lookups, firstWrites, secondWrites atomic.Int32
	var destination atomic.Value
	destination.Store("original")
	transport := projectBindingDoer(func(request *http.Request) (*http.Response, error) {
		var body string
		switch request.URL.Path {
		case resolvePath:
			if request.URL.Query().Get("project") != "team/project" {
				return nil, fmt.Errorf("unexpected project query: %s", request.URL.RawQuery)
			}
			if request.Method != http.MethodGet || request.Body != nil || request.Header.Get("Idempotency-Key") != "" ||
				!strings.HasPrefix(request.Header.Get("Authorization"), "Basic ") {
				return nil, fmt.Errorf("expected an authenticated lookup without write headers or body")
			}
			lookups.Add(1)
			body = fmt.Sprintf(`{"scope_id":%q}`, destination.Load())
		case originalPath:
			firstWrites.Add(1)
			body = `{"dataset_id":"test"}`
		case replacementPath:
			secondWrites.Add(1)
			body = `{"dataset_id":"test"}`
		default:
			return nil, fmt.Errorf("unexpected request: %s", request.URL.Path)
		}
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})
	options := []option.RequestOption{
		option.WithMiddleware(func(request *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if strings.Contains(request.URL.Path, "__cwevals_project__") {
				return nil, fmt.Errorf("middleware received unresolved request path: %s", request.URL.Path)
			}
			return next(request)
		}),
		option.WithProject("team/project"),
		option.WithBaseURL("https://evaluations.test/prefix"),
		option.WithAPIKey("test-key"),
		option.WithHTTPClient(transport),
		option.WithMaxRetries(0),
	}
	client := cwevals.NewClient(options...)
	if lookups.Load() != 0 {
		t.Fatal("constructor resolved the project")
	}
	write := func(client *cwevals.Client, name string) {
		t.Helper()
		if _, err := client.Datasets.New(t.Context(), cwevals.DatasetNewParams{Name: cwevals.F(name)}); err != nil {
			t.Error(err)
		}
	}
	var writes sync.WaitGroup
	for _, name := range []string{"one", "two"} {
		writes.Go(func() { write(client, name) })
	}
	writes.Wait()
	destination.Store("replacement")
	write(client, "three")
	write(cwevals.NewClient(options...), "four")
	legacyOptions := append([]option.RequestOption{option.WithScopeID("replacement")}, options[2:]...)
	write(cwevals.NewClient(legacyOptions...), "legacy")
	if lookups.Load() != 2 || firstWrites.Load() != 3 || secondWrites.Load() != 2 {
		t.Fatalf(
			"got %d lookups, %d original writes and %d replacement writes",
			lookups.Load(),
			firstWrites.Load(),
			secondWrites.Load(),
		)
	}
}
