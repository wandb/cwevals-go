package option

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/wandb/cwevals-go/internal/requestconfig"
)

const projectScopeMarker = "__cwevals_project__"
const projectScopesPrefix = "/v1/namespaces/wandb/scopes/"
const projectScopePath = projectScopesPrefix + projectScopeMarker + "/"

type projectOption string

func (projectOption) Apply(*requestconfig.RequestConfig) error {
	return errors.New("WithProject must be passed to NewClient")
}

// WithProject sets the W&B project path in the form entity/project.
func WithProject(project string) RequestOption {
	return projectOption(project)
}

// InitializeProjectOptions is used by NewClient to allocate project binding per client.
func InitializeProjectOptions(options []RequestOption) []RequestOption {
	projectIndex := -1
	var project projectOption
	for index, option := range options {
		if value, ok := option.(projectOption); ok {
			if projectIndex >= 0 {
				return []RequestOption{projectOptionError("provide only one WithProject")}
			}
			projectIndex, project = index, value
		}
	}
	if projectIndex < 0 {
		return options
	}
	if project == "" {
		return []RequestOption{projectOptionError("project must not be empty")}
	}
	binding := &projectBinding{project: string(project), lock: make(chan struct{}, 1)}
	setScope := requestconfig.PreRequestOptionFunc(func(config *requestconfig.RequestConfig) error {
		if config.ScopeID != nil {
			return errors.New("provide either WithProject or WithScopeID")
		}
		return WithScopeID(projectScopeMarker).Apply(config)
	})
	return slices.Concat(
		[]RequestOption{WithMiddleware(binding.send)},
		options[:projectIndex],
		options[projectIndex+1:],
		[]RequestOption{setScope},
	)
}

func projectOptionError(message string) RequestOption {
	return requestconfig.PreRequestOptionFunc(func(*requestconfig.RequestConfig) error {
		return errors.New(message)
	})
}

type projectBinding struct {
	project string
	lock    chan struct{}
	target  string
	path    string
}

func (binding *projectBinding) send(request *http.Request, next MiddlewareNext) (*http.Response, error) {
	path := request.URL.EscapedPath()
	prefix, suffix, found := strings.Cut(path, projectScopePath)
	if !found {
		if strings.Contains(path, "/scopes/"+projectScopeMarker+"/") {
			return nil, errors.New("project is supported in the wandb namespace")
		}
		return next(request)
	}
	scopePath, response, err := binding.resolve(request, prefix, next)
	if err != nil {
		return response, err
	}
	if response != nil {
		return response, nil
	}

	scoped := request.Clone(request.Context())
	scoped.URL.RawPath = scopePath + suffix
	scoped.URL.Path, err = url.PathUnescape(scoped.URL.RawPath)
	if err != nil {
		return nil, err
	}
	return next(scoped)
}

func (binding *projectBinding) resolve(
	request *http.Request,
	prefix string,
	next MiddlewareNext,
) (string, *http.Response, error) {
	select {
	case binding.lock <- struct{}{}:
		defer func() { <-binding.lock }()
	case <-request.Context().Done():
		return "", nil, request.Context().Err()
	}
	target := request.URL.Scheme + "://" + request.URL.Host + prefix
	if binding.path != "" {
		if target != binding.target {
			return "", nil, errors.New("create a new project client to change the base URL")
		}
		return binding.path, nil, nil
	}

	query := url.Values{"project": {binding.project}}
	lookup, err := http.NewRequestWithContext(request.Context(), http.MethodGet,
		target+"/v1/namespaces/wandb/projects/resolve?"+query.Encode(), nil)
	if err != nil {
		return "", nil, err
	}
	lookup.Header = request.Header.Clone()
	for _, key := range []string{
		"Content-Type", "Content-Length", "Content-Encoding", "Idempotency-Key",
		"Transfer-Encoding", "Expect", "If-Match", "If-None-Match", "If-Modified-Since", "If-Unmodified-Since",
	} {
		lookup.Header.Del(key)
	}
	response, err := next(lookup)
	if err != nil {
		return "", response, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", response, nil
	}
	defer response.Body.Close()

	var result struct {
		ScopeID string `json:"scope_id"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result); err != nil {
		return "", nil, fmt.Errorf("decode project resolution: %w", err)
	}
	switch result.ScopeID {
	case "", ".", "..", projectScopeMarker:
		return "", nil, errors.New("project resolution returned an invalid scope ID")
	}
	binding.target = target
	binding.path = prefix + projectScopesPrefix + url.PathEscape(result.ScopeID) + "/"
	return binding.path, nil, nil
}
