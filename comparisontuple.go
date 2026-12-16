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

// ComparisonTupleService contains methods and other services that help with
// interacting with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewComparisonTupleService] method instead.
type ComparisonTupleService struct {
	Options []option.RequestOption
}

// NewComparisonTupleService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewComparisonTupleService(opts ...option.RequestOption) (r *ComparisonTupleService) {
	r = &ComparisonTupleService{}
	r.Options = opts
	return
}

// Creates missing comparisons for tuples of 2 to 100 distinct published cases.
// Member IDs are sorted by UUID bytes, so every permutation shares one comparison
// ID. Results follow request order.
//
// Request bodies must be at most 16 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *ComparisonTupleService) New(
	ctx context.Context,
	params ComparisonTupleNewParams,
	opts ...option.RequestOption,
) (res *ComparisonTupleNewResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/comparisons/tuples", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Resolves up to 200 unordered case tuples to their deterministic canonical
// comparison IDs, reports which tuples exist in the scope, and optionally returns
// the latest visible scores for up to 100 requested scorer versions on each
// existing tuple.
//
// Each occurrence of a tuple includes its scores. Omit score attributes when
// listing verdicts. For detailed rationales, start with 10 tuples per request and
// reduce the batch size for large attributes or many scorers.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *ComparisonTupleService) Lookup(
	ctx context.Context,
	params ComparisonTupleLookupParams,
	opts ...option.RequestOption,
) (res *ComparisonTupleLookupResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/comparisons/tuples/lookup", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type ComparisonTupleNewResponse struct {
	CommitID           int64                                  `json:"commit_id"            api:"required"`
	Comparisons        []ComparisonTupleNewResponseComparison `json:"comparisons"          api:"required"`
	PublishOperationID string                                 `json:"publish_operation_id" api:"required" format:"uuid"`
	JSON               comparisonTupleNewResponseJSON         `json:"-"`
}

// comparisonTupleNewResponseJSON contains the JSON metadata for the struct
// [ComparisonTupleNewResponse]
type comparisonTupleNewResponseJSON struct {
	CommitID           apijson.Field
	Comparisons        apijson.Field
	PublishOperationID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *ComparisonTupleNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r comparisonTupleNewResponseJSON) RawJSON() string {
	return r.raw
}

type ComparisonTupleNewResponseComparison struct {
	// Member IDs sorted by UUID bytes.
	CaseIDs []string `json:"case_ids" api:"required" format:"uuid"`
	// Deterministic comparison ID for this unordered case tuple.
	ComparisonID string                                   `json:"comparison_id" api:"required" format:"uuid"`
	JSON         comparisonTupleNewResponseComparisonJSON `json:"-"`
}

// comparisonTupleNewResponseComparisonJSON contains the JSON metadata for the
// struct [ComparisonTupleNewResponseComparison]
type comparisonTupleNewResponseComparisonJSON struct {
	CaseIDs      apijson.Field
	ComparisonID apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ComparisonTupleNewResponseComparison) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r comparisonTupleNewResponseComparisonJSON) RawJSON() string {
	return r.raw
}

type ComparisonTupleLookupResponse struct {
	Comparisons []ComparisonTupleLookupResponseComparison `json:"comparisons" api:"required"`
	// Namespace that assigned the scope reference.
	Namespace ComparisonTupleLookupResponseNamespace `json:"namespace" api:"required"`
	ScopeRef  string                                 `json:"scope_ref" api:"required"`
	JSON      comparisonTupleLookupResponseJSON      `json:"-"`
}

// comparisonTupleLookupResponseJSON contains the JSON metadata for the struct
// [ComparisonTupleLookupResponse]
type comparisonTupleLookupResponseJSON struct {
	Comparisons apijson.Field
	Namespace   apijson.Field
	ScopeRef    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ComparisonTupleLookupResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r comparisonTupleLookupResponseJSON) RawJSON() string {
	return r.raw
}

type ComparisonTupleLookupResponseComparison struct {
	// Member IDs sorted by UUID bytes.
	CaseIDs []string `json:"case_ids" api:"required" format:"uuid"`
	// Deterministic comparison ID for this unordered case tuple.
	ComparisonID string `json:"comparison_id" api:"required" format:"uuid"`
	// Whether the canonical tuple comparison has been published in this scope.
	Exists bool `json:"exists" api:"required"`
	// Latest visible scores for the requested scorer_version_ids on this comparison,
	// in request order.
	Scores []ComparisonTupleLookupResponseComparisonsScore `json:"scores" api:"required"`
	JSON   comparisonTupleLookupResponseComparisonJSON     `json:"-"`
}

// comparisonTupleLookupResponseComparisonJSON contains the JSON metadata for the
// struct [ComparisonTupleLookupResponseComparison]
type comparisonTupleLookupResponseComparisonJSON struct {
	CaseIDs      apijson.Field
	ComparisonID apijson.Field
	Exists       apijson.Field
	Scores       apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ComparisonTupleLookupResponseComparison) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r comparisonTupleLookupResponseComparisonJSON) RawJSON() string {
	return r.raw
}

type ComparisonTupleLookupResponseComparisonsScore struct {
	ScoreID         string      `json:"score_id"          api:"required" format:"uuid"`
	ScorerID        string      `json:"scorer_id"         api:"required" format:"uuid"`
	ScorerVersionID string      `json:"scorer_version_id" api:"required" format:"uuid"`
	Value           interface{} `json:"value"             api:"required"`
	// Canonical JSON object of score attributes, present when include_score_attributes
	// is true.
	Attributes map[string]interface{}                            `json:"attributes"`
	JSON       comparisonTupleLookupResponseComparisonsScoreJSON `json:"-"`
}

// comparisonTupleLookupResponseComparisonsScoreJSON contains the JSON metadata for
// the struct [ComparisonTupleLookupResponseComparisonsScore]
type comparisonTupleLookupResponseComparisonsScoreJSON struct {
	ScoreID         apijson.Field
	ScorerID        apijson.Field
	ScorerVersionID apijson.Field
	Value           apijson.Field
	Attributes      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ComparisonTupleLookupResponseComparisonsScore) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r comparisonTupleLookupResponseComparisonsScoreJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type ComparisonTupleLookupResponseNamespace string

const (
	ComparisonTupleLookupResponseNamespaceWandb ComparisonTupleLookupResponseNamespace = "wandb"
)

func (r ComparisonTupleLookupResponseNamespace) IsKnown() bool {
	switch r {
	case ComparisonTupleLookupResponseNamespaceWandb:
		return true
	}
	return false
}

type ComparisonTupleNewParams struct {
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
	// Unordered tuples of published cases to resolve to canonical comparisons.
	Tuples param.Field[[]ComparisonTupleNewParamsTuple] `json:"tuples" api:"required"`
}

func (r ComparisonTupleNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ComparisonTupleNewParamsTuple struct {
	// Distinct case IDs in any order.
	CaseIDs param.Field[[]string] `json:"case_ids" api:"required" format:"uuid"`
}

func (r ComparisonTupleNewParamsTuple) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ComparisonTupleLookupParams struct {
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
	// Unordered tuples of cases to resolve and look up.
	Tuples param.Field[[]ComparisonTupleLookupParamsTuple] `json:"tuples" api:"required"`
	// Include each score's attributes object in the response, such as rationales or
	// blind presentation metadata. Omit or set to false to leave score attributes out.
	IncludeScoreAttributes param.Field[bool] `json:"include_score_attributes"`
	// Optional scorer version IDs whose latest scores on each existing canonical tuple
	// comparison should be returned.
	ScorerVersionIDs param.Field[[]string] `json:"scorer_version_ids" format:"uuid"`
}

func (r ComparisonTupleLookupParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ComparisonTupleLookupParamsTuple struct {
	// Distinct case IDs in any order.
	CaseIDs param.Field[[]string] `json:"case_ids" api:"required" format:"uuid"`
}

func (r ComparisonTupleLookupParamsTuple) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
