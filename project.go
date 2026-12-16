// File generated from our OpenAPI spec by Stainless.

package cwevals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/wandb/cwevals-go/internal/apijson"
	"github.com/wandb/cwevals-go/internal/apiquery"
	"github.com/wandb/cwevals-go/internal/param"
	"github.com/wandb/cwevals-go/internal/requestconfig"
	"github.com/wandb/cwevals-go/option"
)

// ProjectService contains methods and other services that help with interacting
// with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProjectService] method instead.
type ProjectService struct {
	Options []option.RequestOption
}

// NewProjectService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewProjectService(opts ...option.RequestOption) (r *ProjectService) {
	r = &ProjectService{}
	r.Options = opts
	return
}

// Returns the internal project ID for a project the caller can read. Use that ID
// on subsequent requests to keep the evaluation bound to the same project if its
// name changes.
func (r *ProjectService) Resolve(
	ctx context.Context,
	params ProjectResolveParams,
	opts ...option.RequestOption,
) (res *ProjectResolveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.Namespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/projects/resolve", params.Namespace)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

type ProjectResolveResponse struct {
	// Use this ID as the scope for the resolved W&B project.
	ScopeID string                     `json:"scope_id" api:"required"`
	JSON    projectResolveResponseJSON `json:"-"`
}

// projectResolveResponseJSON contains the JSON metadata for the struct
// [ProjectResolveResponse]
type projectResolveResponseJSON struct {
	ScopeID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ProjectResolveResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r projectResolveResponseJSON) RawJSON() string {
	return r.raw
}

type ProjectResolveParams struct {
	// Namespace that owns the project.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// W&B project path in the form entity/project.
	Project param.Field[string] `query:"project" api:"required"`
}

// URLQuery serializes [ProjectResolveParams]'s query parameters as `url.Values`.
func (r ProjectResolveParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
