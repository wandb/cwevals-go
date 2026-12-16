// File generated from our OpenAPI spec by Stainless.

package cwevals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/wandb/cwevals-go/internal/apijson"
	"github.com/wandb/cwevals-go/internal/param"
	"github.com/wandb/cwevals-go/internal/requestconfig"
	"github.com/wandb/cwevals-go/option"
)

// CaseService contains methods and other services that help with interacting with
// the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCaseService] method instead.
type CaseService struct {
	Options []option.RequestOption
}

// NewCaseService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCaseService(opts ...option.RequestOption) (r *CaseService) {
	r = &CaseService{}
	r.Options = opts
	return
}

// Resolves production trace references recorded on the requested published cases
// using the caller's credentials.
//
// Returns resolved entries in request order. Missing cases, cases with no
// production trace, inaccessible targets, and traces without a unique root call
// are omitted.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *CaseService) BatchListProductionTraces(
	ctx context.Context,
	params CaseBatchListProductionTracesParams,
	opts ...option.RequestOption,
) (res *CaseBatchListProductionTracesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&params.ScopeID, precfg.ScopeID)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if params.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/cases/production-traces", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns one published case, including its input, output, variant, attributes,
// and the commit that published it.
//
// The response has no tags. Read a case's tags through a dataset version.
func (r *CaseService) Get(
	ctx context.Context,
	caseID string,
	query CaseGetParams,
	opts ...option.RequestOption,
) (res *CaseGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&query.ScopeID, precfg.ScopeID)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if query.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	if caseID == "" {
		err = errors.New("missing required case_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/cases/%s", query.Namespace, query.ScopeID, caseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Resolves the production trace reference recorded on a published case using the
// caller's credentials.
//
// Returns an empty object when the case has no production trace, the target trace
// cannot be read by the caller, or its root call cannot be uniquely identified.
func (r *CaseService) GetProductionTrace(
	ctx context.Context,
	caseID string,
	query CaseGetProductionTraceParams,
	opts ...option.RequestOption,
) (res *CaseGetProductionTraceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&query.ScopeID, precfg.ScopeID)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if query.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	if caseID == "" {
		err = errors.New("missing required case_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/cases/%s/production-trace", query.Namespace, query.ScopeID, caseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type CaseBatchListProductionTracesResponse struct {
	// Resolved production traces in request order for cases with a readable trace and
	// unique root call. Missing, untraced, ambiguous, and inaccessible cases are
	// omitted.
	ProductionTraces []CaseBatchListProductionTracesResponseProductionTrace `json:"production_traces" api:"required"`
	JSON             caseBatchListProductionTracesResponseJSON              `json:"-"`
}

// caseBatchListProductionTracesResponseJSON contains the JSON metadata for the
// struct [CaseBatchListProductionTracesResponse]
type caseBatchListProductionTracesResponseJSON struct {
	ProductionTraces apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CaseBatchListProductionTracesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseBatchListProductionTracesResponseJSON) RawJSON() string {
	return r.raw
}

type CaseBatchListProductionTracesResponseProductionTrace struct {
	CaseID          string                                                               `json:"case_id"          api:"required" format:"uuid"`
	ProductionTrace CaseBatchListProductionTracesResponseProductionTracesProductionTrace `json:"production_trace" api:"required"`
	JSON            caseBatchListProductionTracesResponseProductionTraceJSON             `json:"-"`
}

// caseBatchListProductionTracesResponseProductionTraceJSON contains the JSON
// metadata for the struct [CaseBatchListProductionTracesResponseProductionTrace]
type caseBatchListProductionTracesResponseProductionTraceJSON struct {
	CaseID          apijson.Field
	ProductionTrace apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CaseBatchListProductionTracesResponseProductionTrace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseBatchListProductionTracesResponseProductionTraceJSON) RawJSON() string {
	return r.raw
}

type CaseBatchListProductionTracesResponseProductionTracesProductionTrace struct {
	// Entity that owns the production trace.
	Entity string `json:"entity" api:"required"`
	// Project that owns the production trace.
	Project string `json:"project" api:"required"`
	// Root Weave call identifier resolved for the trace.
	RootCallID string `json:"root_call_id" api:"required"`
	// Production trace identifier within the target project.
	TraceID string                                                                   `json:"trace_id" api:"required"`
	JSON    caseBatchListProductionTracesResponseProductionTracesProductionTraceJSON `json:"-"`
}

// caseBatchListProductionTracesResponseProductionTracesProductionTraceJSON
// contains the JSON metadata for the struct
// [CaseBatchListProductionTracesResponseProductionTracesProductionTrace]
type caseBatchListProductionTracesResponseProductionTracesProductionTraceJSON struct {
	Entity      apijson.Field
	Project     apijson.Field
	RootCallID  apijson.Field
	TraceID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CaseBatchListProductionTracesResponseProductionTracesProductionTrace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseBatchListProductionTracesResponseProductionTracesProductionTraceJSON) RawJSON() string {
	return r.raw
}

type CaseGetResponse struct {
	Attributes map[string]interface{} `json:"attributes"  api:"required"`
	CaseID     string                 `json:"case_id"     api:"required"          format:"uuid"`
	CommitID   int64                  `json:"commit_id"   api:"required"`
	ExampleKey string                 `json:"example_key" api:"required,nullable"`
	Input      interface{}            `json:"input"       api:"required"`
	// Namespace that assigned the scope reference.
	Namespace CaseGetResponseNamespace `json:"namespace" api:"required"`
	Output    interface{}              `json:"output"    api:"required"`
	ScopeRef  string                   `json:"scope_ref" api:"required"`
	Variant   string                   `json:"variant"   api:"required,nullable"`
	JSON      caseGetResponseJSON      `json:"-"`
}

// caseGetResponseJSON contains the JSON metadata for the struct [CaseGetResponse]
type caseGetResponseJSON struct {
	Attributes  apijson.Field
	CaseID      apijson.Field
	CommitID    apijson.Field
	ExampleKey  apijson.Field
	Input       apijson.Field
	Namespace   apijson.Field
	Output      apijson.Field
	ScopeRef    apijson.Field
	Variant     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CaseGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseGetResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type CaseGetResponseNamespace string

const (
	CaseGetResponseNamespaceWandb CaseGetResponseNamespace = "wandb"
)

func (r CaseGetResponseNamespace) IsKnown() bool {
	switch r {
	case CaseGetResponseNamespaceWandb:
		return true
	}
	return false
}

type CaseGetProductionTraceResponse struct {
	// Resolved production trace reference when the case records one and the caller can
	// read the target trace.
	ProductionTrace CaseGetProductionTraceResponseProductionTrace `json:"production_trace"`
	JSON            caseGetProductionTraceResponseJSON            `json:"-"`
}

// caseGetProductionTraceResponseJSON contains the JSON metadata for the struct
// [CaseGetProductionTraceResponse]
type caseGetProductionTraceResponseJSON struct {
	ProductionTrace apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *CaseGetProductionTraceResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseGetProductionTraceResponseJSON) RawJSON() string {
	return r.raw
}

// Resolved production trace reference when the case records one and the caller can
// read the target trace.
type CaseGetProductionTraceResponseProductionTrace struct {
	// Entity that owns the production trace.
	Entity string `json:"entity" api:"required"`
	// Project that owns the production trace.
	Project string `json:"project" api:"required"`
	// Root Weave call identifier resolved for the trace.
	RootCallID string `json:"root_call_id" api:"required"`
	// Production trace identifier within the target project.
	TraceID string                                            `json:"trace_id" api:"required"`
	JSON    caseGetProductionTraceResponseProductionTraceJSON `json:"-"`
}

// caseGetProductionTraceResponseProductionTraceJSON contains the JSON metadata for
// the struct [CaseGetProductionTraceResponseProductionTrace]
type caseGetProductionTraceResponseProductionTraceJSON struct {
	Entity      apijson.Field
	Project     apijson.Field
	RootCallID  apijson.Field
	TraceID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CaseGetProductionTraceResponseProductionTrace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r caseGetProductionTraceResponseProductionTraceJSON) RawJSON() string {
	return r.raw
}

type CaseBatchListProductionTracesParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID param.Field[string] `path:"scope_id" api:"required"`
	// Unique case IDs to resolve, in response order.
	CaseIDs param.Field[[]string] `json:"case_ids" api:"required" format:"uuid"`
}

func (r CaseBatchListProductionTracesParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CaseGetParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID param.Field[string] `path:"scope_id" api:"required"`
}

type CaseGetProductionTraceParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID param.Field[string] `path:"scope_id" api:"required"`
}
