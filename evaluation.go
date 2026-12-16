// File generated from our OpenAPI spec by Stainless.

package cwevals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/tidwall/gjson"
	"github.com/wandb/cwevals-go/internal/apijson"
	"github.com/wandb/cwevals-go/internal/apiquery"
	"github.com/wandb/cwevals-go/internal/param"
	"github.com/wandb/cwevals-go/internal/requestconfig"
	"github.com/wandb/cwevals-go/option"
)

// EvaluationService contains methods and other services that help with interacting
// with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEvaluationService] method instead.
type EvaluationService struct {
	Options        []option.RequestOption
	Progress       *EvaluationProgressService
	Scores         *EvaluationScoreService
	Metrics        *EvaluationMetricService
	ScoreMetrics   *EvaluationScoreMetricService
	Rows           *EvaluationRowService
	TrajectoryRows *EvaluationTrajectoryRowService
	Scorers        *EvaluationScorerService
	Queries        *EvaluationQueryService
	Versions       *EvaluationVersionService
}

// NewEvaluationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewEvaluationService(opts ...option.RequestOption) (r *EvaluationService) {
	r = &EvaluationService{}
	r.Options = opts
	r.Progress = NewEvaluationProgressService(opts...)
	r.Scores = NewEvaluationScoreService(opts...)
	r.Metrics = NewEvaluationMetricService(opts...)
	r.ScoreMetrics = NewEvaluationScoreMetricService(opts...)
	r.Rows = NewEvaluationRowService(opts...)
	r.TrajectoryRows = NewEvaluationTrajectoryRowService(opts...)
	r.Scorers = NewEvaluationScorerService(opts...)
	r.Queries = NewEvaluationQueryService(opts...)
	r.Versions = NewEvaluationVersionService(opts...)
	return
}

// Defines which data and target kind an evaluation uses. This operation stores a
// definition. It does not run a model or calculate scores.
//
// When `source` is omitted, creates an empty live Dataset in the same transaction.
// To use existing data, choose one source:
//
//   - **Fixed:** Set `source.kind` to `fixed` and provide
//     `source.dataset_version_id` to evaluate a specific dataset version.
//   - **Live:** Set `source.kind` to `live` and provide `source.dataset_id` to
//     follow a dataset's current head.
//
// Provide only the ID for the selected source kind. A source outside the requested
// scope returns 404. Attributes are stored as canonical JSON. An exact retry with
// the same idempotency key returns the original response.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *EvaluationService) New(
	ctx context.Context,
	params EvaluationNewParams,
	opts ...option.RequestOption,
) (res *EvaluationNewResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Replaces the evaluation's name, attributes, or both. Omitted fields keep their
// values, and attributes are replaced as a whole object. Attributes of more than
// 16384 canonical JSON bytes, or with a number outside the 64-bit float range,
// return 400. A body without either field is rejected. The source, primary target
// kind, evaluation versions, saved queries, and metrics are unchanged. Concurrent
// updates are last-writer-wins. A retry with the same Idempotency-Key replays the
// first response.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *EvaluationService) Update(
	ctx context.Context,
	evaluationID string,
	params EvaluationUpdateParams,
	opts ...option.RequestOption,
) (res *EvaluationUpdateResponse, err error) {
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
	if evaluationID == "" {
		err = errors.New("missing required evaluation_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/%s", params.Namespace, params.ScopeID, evaluationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns evaluations in creation order, including evaluations created through the
// evaluation table API. Supplied discovery filters are combined before pagination.
// A scope with no matching evaluations returns an empty page. `created_before`
// must be later than `created_after` when both are supplied. `created_within`
// cannot be combined with `created_after` or `created_before`. It is measured back
// from the time of the first page's request, and `next_cursor` carries that time,
// so every page of the query has the same lower bound. When `tags` is supplied, a
// request may return fewer than `limit` items (including zero) with a non-empty
// `next_cursor`, because a deployment without attribute index reads scans a
// bounded number of candidate evaluations. Keep paging until `next_cursor` is
// empty. Own-only filtering returns 501 until the creator metadata schema is
// installed. `filter` returns 501 until the deployment turns on attribute index
// reads.
func (r *EvaluationService) List(
	ctx context.Context,
	params EvaluationListParams,
	opts ...option.RequestOption,
) (res *EvaluationListResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Soft-deletes the evaluation. It, its evaluation versions, saved queries, saved
// views, query results, metrics, rows, trajectory rows, and evaluation table
// routes then return 404, and writes to them are rejected with 404. Its source
// dataset and its scores are unchanged. An absent or already deleted evaluation
// returns 404. A retry with the same Idempotency-Key replays the first response.
func (r *EvaluationService) Delete(
	ctx context.Context,
	evaluationID string,
	body EvaluationDeleteParams,
	opts ...option.RequestOption,
) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return err
	}
	requestconfig.UseDefaultParam(&body.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&body.ScopeID, precfg.ScopeID)
	if body.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return err
	}
	if body.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return err
	}
	if evaluationID == "" {
		err = errors.New("missing required evaluation_id parameter")
		return err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/%s", body.Namespace, body.ScopeID, evaluationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns the evaluation definition in the same form as the create response,
// reflecting any updates to its name or attributes while its source and primary
// target kind stay fixed. An evaluation that does not exist or is outside the
// requested scope returns 404.
func (r *EvaluationService) Get(
	ctx context.Context,
	evaluationID string,
	query EvaluationGetParams,
	opts ...option.RequestOption,
) (res *EvaluationGetResponse, err error) {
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
	if evaluationID == "" {
		err = errors.New("missing required evaluation_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/%s", query.Namespace, query.ScopeID, evaluationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Groups the evaluations that match `filters` by one field and aggregates their
// Score and reported metrics per group, giving each run equal weight or pooling
// the scored targets of Score metrics. This operation does not change the
// evaluations.
//
// Each group returns its run count, source Datasets, member runs, and for each
// metric the aggregated value with the min, max, and sample standard deviation of
// its runs' values. A Score metric also counts the group's scored and total
// targets. A run's targets are its primary target kind: Cases, or Trajectories
// with children included. Score metrics read each run's latest data: the targets
// of its live Dataset head or fixed DatasetVersion, and the newest Score per
// target published by the cutoff. The No value group, with a null key, comes last
// whatever the sort.
//
// One request groups at most 1,000 evaluations. Filters that match more return
// 400, so narrow them. Without attribute index reads, a `tags` filter where 1,000
// or more evaluations match the other filters also returns 400. Each page
// recomputes the groups from the evaluations that match when it is read, and reads
// metrics at the first page's cutoff. A cursor works only with the filters,
// grouping, aggregation, sort, metrics, unscored reason field, weighting, and
// scorer versions that produced it.
//
// Own-only filtering returns 501 until the creator metadata schema is installed,
// and `filters.filter` returns 501 until the deployment turns on attribute index
// reads.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *EvaluationService) Group(
	ctx context.Context,
	params EvaluationGroupParams,
	opts ...option.RequestOption,
) (res *EvaluationGroupResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/groups", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Logs results for one variant to a live case evaluation using canonical dataset
// membership, cases, scorers, and scores. It does not calculate scores. No dataset
// or case IDs are required.
//
// Results with the same variant and example key reuse one canonical case while it
// belongs to the source dataset, including across requests and evaluations. After
// removal, a fresh log for the same variant and key creates a new case. Supplied
// scores merge with earlier scores. Missing scores leave earlier values unchanged.
// A repeated score uses the latest published value, with later result order
// winning within one request. Scorer names select the evaluation's immutable
// scorer versions. New names infer number, boolean, or string types on first use.
// Existing definitions are never changed by logging.
//
// A request is limited to 10000 results, 10000 total scores, and 1000 distinct
// scorer names.
//
// An exact retry with the same Idempotency-Key returns the same IDs. A changed
// payload with that key returns 409. Writes are resumable, not atomic across the
// batch: after an interrupted request, some canonical resources may already be
// visible. Retry the unchanged request with the same key to finish it without
// duplicate examples. If another request is still creating an example, retry after
// publication_pending. A new Idempotency-Key adds scores to the cases currently
// bound to the example keys. Current and frozen evaluation rows use the existing
// read APIs.
//
// Request bodies must be at most 16 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *EvaluationService) Log(
	ctx context.Context,
	evaluationID string,
	params EvaluationLogParams,
	opts ...option.RequestOption,
) (res *EvaluationLogResponse, err error) {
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
	if evaluationID == "" {
		err = errors.New("missing required evaluation_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/%s/log", params.Namespace, params.ScopeID, evaluationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type EvaluationNewResponse struct {
	Attributes   map[string]interface{} `json:"attributes"    api:"required"`
	EvaluationID string                 `json:"evaluation_id" api:"required" format:"uuid"`
	Name         string                 `json:"name"          api:"required"`
	// Namespace that assigned the scope reference.
	Namespace         EvaluationNewResponseNamespace         `json:"namespace"           api:"required"`
	PrimaryTargetKind EvaluationNewResponsePrimaryTargetKind `json:"primary_target_kind" api:"required"`
	ScopeRef          string                                 `json:"scope_ref"           api:"required"`
	Source            EvaluationNewResponseSource            `json:"source"              api:"required"`
	JSON              evaluationNewResponseJSON              `json:"-"`
}

// evaluationNewResponseJSON contains the JSON metadata for the struct
// [EvaluationNewResponse]
type evaluationNewResponseJSON struct {
	Attributes        apijson.Field
	EvaluationID      apijson.Field
	Name              apijson.Field
	Namespace         apijson.Field
	PrimaryTargetKind apijson.Field
	ScopeRef          apijson.Field
	Source            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *EvaluationNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationNewResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type EvaluationNewResponseNamespace string

const (
	EvaluationNewResponseNamespaceWandb EvaluationNewResponseNamespace = "wandb"
)

func (r EvaluationNewResponseNamespace) IsKnown() bool {
	switch r {
	case EvaluationNewResponseNamespaceWandb:
		return true
	}
	return false
}

type EvaluationNewResponsePrimaryTargetKind string

const (
	EvaluationNewResponsePrimaryTargetKindCase       EvaluationNewResponsePrimaryTargetKind = "case"
	EvaluationNewResponsePrimaryTargetKindTrajectory EvaluationNewResponsePrimaryTargetKind = "trajectory"
)

func (r EvaluationNewResponsePrimaryTargetKind) IsKnown() bool {
	switch r {
	case EvaluationNewResponsePrimaryTargetKindCase, EvaluationNewResponsePrimaryTargetKindTrajectory:
		return true
	}
	return false
}

type EvaluationNewResponseSource struct {
	Kind             EvaluationNewResponseSourceKind `json:"kind"               api:"required"`
	DatasetID        string                          `json:"dataset_id"                        format:"uuid"`
	DatasetVersionID string                          `json:"dataset_version_id"                format:"uuid"`
	JSON             evaluationNewResponseSourceJSON `json:"-"`
	union            EvaluationNewResponseSourceUnion
}

// evaluationNewResponseSourceJSON contains the JSON metadata for the struct
// [EvaluationNewResponseSource]
type evaluationNewResponseSourceJSON struct {
	Kind             apijson.Field
	DatasetID        apijson.Field
	DatasetVersionID apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r evaluationNewResponseSourceJSON) RawJSON() string {
	return r.raw
}

func (r *EvaluationNewResponseSource) UnmarshalJSON(data []byte) (err error) {
	*r = EvaluationNewResponseSource{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [EvaluationNewResponseSourceUnion] interface which you can
// cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [EvaluationNewResponseSourceFixedEvaluationSource],
// [EvaluationNewResponseSourceLiveEvaluationSource].
func (r EvaluationNewResponseSource) AsUnion() EvaluationNewResponseSourceUnion {
	return r.union
}

// Union satisfied by [EvaluationNewResponseSourceFixedEvaluationSource] or
// [EvaluationNewResponseSourceLiveEvaluationSource].
type EvaluationNewResponseSourceUnion interface {
	implementsEvaluationNewResponseSource()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*EvaluationNewResponseSourceUnion)(nil)).Elem(),
		"kind",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationNewResponseSourceFixedEvaluationSource{}),
			DiscriminatorValue: "fixed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationNewResponseSourceLiveEvaluationSource{}),
			DiscriminatorValue: "live",
		},
	)
}

type EvaluationNewResponseSourceFixedEvaluationSource struct {
	DatasetVersionID string                                               `json:"dataset_version_id" api:"required" format:"uuid"`
	Kind             EvaluationNewResponseSourceFixedEvaluationSourceKind `json:"kind"               api:"required"`
	JSON             evaluationNewResponseSourceFixedEvaluationSourceJSON `json:"-"`
}

// evaluationNewResponseSourceFixedEvaluationSourceJSON contains the JSON metadata
// for the struct [EvaluationNewResponseSourceFixedEvaluationSource]
type evaluationNewResponseSourceFixedEvaluationSourceJSON struct {
	DatasetVersionID apijson.Field
	Kind             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *EvaluationNewResponseSourceFixedEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationNewResponseSourceFixedEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationNewResponseSourceFixedEvaluationSource) implementsEvaluationNewResponseSource() {}

type EvaluationNewResponseSourceFixedEvaluationSourceKind string

const (
	EvaluationNewResponseSourceFixedEvaluationSourceKindFixed EvaluationNewResponseSourceFixedEvaluationSourceKind = "fixed"
)

func (r EvaluationNewResponseSourceFixedEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewResponseSourceFixedEvaluationSourceKindFixed:
		return true
	}
	return false
}

type EvaluationNewResponseSourceLiveEvaluationSource struct {
	DatasetID string                                              `json:"dataset_id" api:"required" format:"uuid"`
	Kind      EvaluationNewResponseSourceLiveEvaluationSourceKind `json:"kind"       api:"required"`
	JSON      evaluationNewResponseSourceLiveEvaluationSourceJSON `json:"-"`
}

// evaluationNewResponseSourceLiveEvaluationSourceJSON contains the JSON metadata
// for the struct [EvaluationNewResponseSourceLiveEvaluationSource]
type evaluationNewResponseSourceLiveEvaluationSourceJSON struct {
	DatasetID   apijson.Field
	Kind        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationNewResponseSourceLiveEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationNewResponseSourceLiveEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationNewResponseSourceLiveEvaluationSource) implementsEvaluationNewResponseSource() {}

type EvaluationNewResponseSourceLiveEvaluationSourceKind string

const (
	EvaluationNewResponseSourceLiveEvaluationSourceKindLive EvaluationNewResponseSourceLiveEvaluationSourceKind = "live"
)

func (r EvaluationNewResponseSourceLiveEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewResponseSourceLiveEvaluationSourceKindLive:
		return true
	}
	return false
}

type EvaluationNewResponseSourceKind string

const (
	EvaluationNewResponseSourceKindFixed EvaluationNewResponseSourceKind = "fixed"
	EvaluationNewResponseSourceKindLive  EvaluationNewResponseSourceKind = "live"
)

func (r EvaluationNewResponseSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewResponseSourceKindFixed, EvaluationNewResponseSourceKindLive:
		return true
	}
	return false
}

type EvaluationUpdateResponse struct {
	Attributes   map[string]interface{} `json:"attributes"    api:"required"`
	EvaluationID string                 `json:"evaluation_id" api:"required" format:"uuid"`
	Name         string                 `json:"name"          api:"required"`
	// Namespace that assigned the scope reference.
	Namespace         EvaluationUpdateResponseNamespace         `json:"namespace"           api:"required"`
	PrimaryTargetKind EvaluationUpdateResponsePrimaryTargetKind `json:"primary_target_kind" api:"required"`
	ScopeRef          string                                    `json:"scope_ref"           api:"required"`
	Source            EvaluationUpdateResponseSource            `json:"source"              api:"required"`
	JSON              evaluationUpdateResponseJSON              `json:"-"`
}

// evaluationUpdateResponseJSON contains the JSON metadata for the struct
// [EvaluationUpdateResponse]
type evaluationUpdateResponseJSON struct {
	Attributes        apijson.Field
	EvaluationID      apijson.Field
	Name              apijson.Field
	Namespace         apijson.Field
	PrimaryTargetKind apijson.Field
	ScopeRef          apijson.Field
	Source            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *EvaluationUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationUpdateResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type EvaluationUpdateResponseNamespace string

const (
	EvaluationUpdateResponseNamespaceWandb EvaluationUpdateResponseNamespace = "wandb"
)

func (r EvaluationUpdateResponseNamespace) IsKnown() bool {
	switch r {
	case EvaluationUpdateResponseNamespaceWandb:
		return true
	}
	return false
}

type EvaluationUpdateResponsePrimaryTargetKind string

const (
	EvaluationUpdateResponsePrimaryTargetKindCase       EvaluationUpdateResponsePrimaryTargetKind = "case"
	EvaluationUpdateResponsePrimaryTargetKindTrajectory EvaluationUpdateResponsePrimaryTargetKind = "trajectory"
)

func (r EvaluationUpdateResponsePrimaryTargetKind) IsKnown() bool {
	switch r {
	case EvaluationUpdateResponsePrimaryTargetKindCase, EvaluationUpdateResponsePrimaryTargetKindTrajectory:
		return true
	}
	return false
}

type EvaluationUpdateResponseSource struct {
	Kind             EvaluationUpdateResponseSourceKind `json:"kind"               api:"required"`
	DatasetID        string                             `json:"dataset_id"                        format:"uuid"`
	DatasetVersionID string                             `json:"dataset_version_id"                format:"uuid"`
	JSON             evaluationUpdateResponseSourceJSON `json:"-"`
	union            EvaluationUpdateResponseSourceUnion
}

// evaluationUpdateResponseSourceJSON contains the JSON metadata for the struct
// [EvaluationUpdateResponseSource]
type evaluationUpdateResponseSourceJSON struct {
	Kind             apijson.Field
	DatasetID        apijson.Field
	DatasetVersionID apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r evaluationUpdateResponseSourceJSON) RawJSON() string {
	return r.raw
}

func (r *EvaluationUpdateResponseSource) UnmarshalJSON(data []byte) (err error) {
	*r = EvaluationUpdateResponseSource{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [EvaluationUpdateResponseSourceUnion] interface which you can
// cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [EvaluationUpdateResponseSourceFixedEvaluationSource],
// [EvaluationUpdateResponseSourceLiveEvaluationSource].
func (r EvaluationUpdateResponseSource) AsUnion() EvaluationUpdateResponseSourceUnion {
	return r.union
}

// Union satisfied by [EvaluationUpdateResponseSourceFixedEvaluationSource] or
// [EvaluationUpdateResponseSourceLiveEvaluationSource].
type EvaluationUpdateResponseSourceUnion interface {
	implementsEvaluationUpdateResponseSource()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*EvaluationUpdateResponseSourceUnion)(nil)).Elem(),
		"kind",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationUpdateResponseSourceFixedEvaluationSource{}),
			DiscriminatorValue: "fixed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationUpdateResponseSourceLiveEvaluationSource{}),
			DiscriminatorValue: "live",
		},
	)
}

type EvaluationUpdateResponseSourceFixedEvaluationSource struct {
	DatasetVersionID string                                                  `json:"dataset_version_id" api:"required" format:"uuid"`
	Kind             EvaluationUpdateResponseSourceFixedEvaluationSourceKind `json:"kind"               api:"required"`
	JSON             evaluationUpdateResponseSourceFixedEvaluationSourceJSON `json:"-"`
}

// evaluationUpdateResponseSourceFixedEvaluationSourceJSON contains the JSON
// metadata for the struct [EvaluationUpdateResponseSourceFixedEvaluationSource]
type evaluationUpdateResponseSourceFixedEvaluationSourceJSON struct {
	DatasetVersionID apijson.Field
	Kind             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *EvaluationUpdateResponseSourceFixedEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationUpdateResponseSourceFixedEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationUpdateResponseSourceFixedEvaluationSource) implementsEvaluationUpdateResponseSource() {
}

type EvaluationUpdateResponseSourceFixedEvaluationSourceKind string

const (
	EvaluationUpdateResponseSourceFixedEvaluationSourceKindFixed EvaluationUpdateResponseSourceFixedEvaluationSourceKind = "fixed"
)

func (r EvaluationUpdateResponseSourceFixedEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationUpdateResponseSourceFixedEvaluationSourceKindFixed:
		return true
	}
	return false
}

type EvaluationUpdateResponseSourceLiveEvaluationSource struct {
	DatasetID string                                                 `json:"dataset_id" api:"required" format:"uuid"`
	Kind      EvaluationUpdateResponseSourceLiveEvaluationSourceKind `json:"kind"       api:"required"`
	JSON      evaluationUpdateResponseSourceLiveEvaluationSourceJSON `json:"-"`
}

// evaluationUpdateResponseSourceLiveEvaluationSourceJSON contains the JSON
// metadata for the struct [EvaluationUpdateResponseSourceLiveEvaluationSource]
type evaluationUpdateResponseSourceLiveEvaluationSourceJSON struct {
	DatasetID   apijson.Field
	Kind        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationUpdateResponseSourceLiveEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationUpdateResponseSourceLiveEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationUpdateResponseSourceLiveEvaluationSource) implementsEvaluationUpdateResponseSource() {
}

type EvaluationUpdateResponseSourceLiveEvaluationSourceKind string

const (
	EvaluationUpdateResponseSourceLiveEvaluationSourceKindLive EvaluationUpdateResponseSourceLiveEvaluationSourceKind = "live"
)

func (r EvaluationUpdateResponseSourceLiveEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationUpdateResponseSourceLiveEvaluationSourceKindLive:
		return true
	}
	return false
}

type EvaluationUpdateResponseSourceKind string

const (
	EvaluationUpdateResponseSourceKindFixed EvaluationUpdateResponseSourceKind = "fixed"
	EvaluationUpdateResponseSourceKindLive  EvaluationUpdateResponseSourceKind = "live"
)

func (r EvaluationUpdateResponseSourceKind) IsKnown() bool {
	switch r {
	case EvaluationUpdateResponseSourceKindFixed, EvaluationUpdateResponseSourceKindLive:
		return true
	}
	return false
}

type EvaluationListResponse struct {
	Evaluations []EvaluationListResponseEvaluation `json:"evaluations" api:"required"`
	NextCursor  string                             `json:"next_cursor"`
	JSON        evaluationListResponseJSON         `json:"-"`
}

// evaluationListResponseJSON contains the JSON metadata for the struct
// [EvaluationListResponse]
type evaluationListResponseJSON struct {
	Evaluations apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationListResponseJSON) RawJSON() string {
	return r.raw
}

type EvaluationListResponseEvaluation struct {
	Attributes   map[string]interface{} `json:"attributes"    api:"required"`
	EvaluationID string                 `json:"evaluation_id" api:"required" format:"uuid"`
	Name         string                 `json:"name"          api:"required"`
	// Namespace that assigned the scope reference.
	Namespace         EvaluationListResponseEvaluationsNamespace         `json:"namespace"           api:"required"`
	PrimaryTargetKind EvaluationListResponseEvaluationsPrimaryTargetKind `json:"primary_target_kind" api:"required"`
	ScopeRef          string                                             `json:"scope_ref"           api:"required"`
	Source            EvaluationListResponseEvaluationsSource            `json:"source"              api:"required"`
	JSON              evaluationListResponseEvaluationJSON               `json:"-"`
}

// evaluationListResponseEvaluationJSON contains the JSON metadata for the struct
// [EvaluationListResponseEvaluation]
type evaluationListResponseEvaluationJSON struct {
	Attributes        apijson.Field
	EvaluationID      apijson.Field
	Name              apijson.Field
	Namespace         apijson.Field
	PrimaryTargetKind apijson.Field
	ScopeRef          apijson.Field
	Source            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *EvaluationListResponseEvaluation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationListResponseEvaluationJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type EvaluationListResponseEvaluationsNamespace string

const (
	EvaluationListResponseEvaluationsNamespaceWandb EvaluationListResponseEvaluationsNamespace = "wandb"
)

func (r EvaluationListResponseEvaluationsNamespace) IsKnown() bool {
	switch r {
	case EvaluationListResponseEvaluationsNamespaceWandb:
		return true
	}
	return false
}

type EvaluationListResponseEvaluationsPrimaryTargetKind string

const (
	EvaluationListResponseEvaluationsPrimaryTargetKindCase       EvaluationListResponseEvaluationsPrimaryTargetKind = "case"
	EvaluationListResponseEvaluationsPrimaryTargetKindTrajectory EvaluationListResponseEvaluationsPrimaryTargetKind = "trajectory"
)

func (r EvaluationListResponseEvaluationsPrimaryTargetKind) IsKnown() bool {
	switch r {
	case EvaluationListResponseEvaluationsPrimaryTargetKindCase,
		EvaluationListResponseEvaluationsPrimaryTargetKindTrajectory:
		return true
	}
	return false
}

type EvaluationListResponseEvaluationsSource struct {
	Kind             EvaluationListResponseEvaluationsSourceKind `json:"kind"               api:"required"`
	DatasetID        string                                      `json:"dataset_id"                        format:"uuid"`
	DatasetVersionID string                                      `json:"dataset_version_id"                format:"uuid"`
	JSON             evaluationListResponseEvaluationsSourceJSON `json:"-"`
	union            EvaluationListResponseEvaluationsSourceUnion
}

// evaluationListResponseEvaluationsSourceJSON contains the JSON metadata for the
// struct [EvaluationListResponseEvaluationsSource]
type evaluationListResponseEvaluationsSourceJSON struct {
	Kind             apijson.Field
	DatasetID        apijson.Field
	DatasetVersionID apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r evaluationListResponseEvaluationsSourceJSON) RawJSON() string {
	return r.raw
}

func (r *EvaluationListResponseEvaluationsSource) UnmarshalJSON(data []byte) (err error) {
	*r = EvaluationListResponseEvaluationsSource{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [EvaluationListResponseEvaluationsSourceUnion] interface which
// you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [EvaluationListResponseEvaluationsSourceFixedEvaluationSource],
// [EvaluationListResponseEvaluationsSourceLiveEvaluationSource].
func (r EvaluationListResponseEvaluationsSource) AsUnion() EvaluationListResponseEvaluationsSourceUnion {
	return r.union
}

// Union satisfied by
// [EvaluationListResponseEvaluationsSourceFixedEvaluationSource] or
// [EvaluationListResponseEvaluationsSourceLiveEvaluationSource].
type EvaluationListResponseEvaluationsSourceUnion interface {
	implementsEvaluationListResponseEvaluationsSource()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*EvaluationListResponseEvaluationsSourceUnion)(nil)).Elem(),
		"kind",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationListResponseEvaluationsSourceFixedEvaluationSource{}),
			DiscriminatorValue: "fixed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationListResponseEvaluationsSourceLiveEvaluationSource{}),
			DiscriminatorValue: "live",
		},
	)
}

type EvaluationListResponseEvaluationsSourceFixedEvaluationSource struct {
	DatasetVersionID string                                                           `json:"dataset_version_id" api:"required" format:"uuid"`
	Kind             EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKind `json:"kind"               api:"required"`
	JSON             evaluationListResponseEvaluationsSourceFixedEvaluationSourceJSON `json:"-"`
}

// evaluationListResponseEvaluationsSourceFixedEvaluationSourceJSON contains the
// JSON metadata for the struct
// [EvaluationListResponseEvaluationsSourceFixedEvaluationSource]
type evaluationListResponseEvaluationsSourceFixedEvaluationSourceJSON struct {
	DatasetVersionID apijson.Field
	Kind             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *EvaluationListResponseEvaluationsSourceFixedEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationListResponseEvaluationsSourceFixedEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationListResponseEvaluationsSourceFixedEvaluationSource) implementsEvaluationListResponseEvaluationsSource() {
}

type EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKind string

const (
	EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKindFixed EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKind = "fixed"
)

func (r EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationListResponseEvaluationsSourceFixedEvaluationSourceKindFixed:
		return true
	}
	return false
}

type EvaluationListResponseEvaluationsSourceLiveEvaluationSource struct {
	DatasetID string                                                          `json:"dataset_id" api:"required" format:"uuid"`
	Kind      EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKind `json:"kind"       api:"required"`
	JSON      evaluationListResponseEvaluationsSourceLiveEvaluationSourceJSON `json:"-"`
}

// evaluationListResponseEvaluationsSourceLiveEvaluationSourceJSON contains the
// JSON metadata for the struct
// [EvaluationListResponseEvaluationsSourceLiveEvaluationSource]
type evaluationListResponseEvaluationsSourceLiveEvaluationSourceJSON struct {
	DatasetID   apijson.Field
	Kind        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationListResponseEvaluationsSourceLiveEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationListResponseEvaluationsSourceLiveEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationListResponseEvaluationsSourceLiveEvaluationSource) implementsEvaluationListResponseEvaluationsSource() {
}

type EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKind string

const (
	EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKindLive EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKind = "live"
)

func (r EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationListResponseEvaluationsSourceLiveEvaluationSourceKindLive:
		return true
	}
	return false
}

type EvaluationListResponseEvaluationsSourceKind string

const (
	EvaluationListResponseEvaluationsSourceKindFixed EvaluationListResponseEvaluationsSourceKind = "fixed"
	EvaluationListResponseEvaluationsSourceKindLive  EvaluationListResponseEvaluationsSourceKind = "live"
)

func (r EvaluationListResponseEvaluationsSourceKind) IsKnown() bool {
	switch r {
	case EvaluationListResponseEvaluationsSourceKindFixed, EvaluationListResponseEvaluationsSourceKindLive:
		return true
	}
	return false
}

type EvaluationGetResponse struct {
	Attributes   map[string]interface{} `json:"attributes"    api:"required"`
	EvaluationID string                 `json:"evaluation_id" api:"required" format:"uuid"`
	Name         string                 `json:"name"          api:"required"`
	// Namespace that assigned the scope reference.
	Namespace         EvaluationGetResponseNamespace         `json:"namespace"           api:"required"`
	PrimaryTargetKind EvaluationGetResponsePrimaryTargetKind `json:"primary_target_kind" api:"required"`
	ScopeRef          string                                 `json:"scope_ref"           api:"required"`
	Source            EvaluationGetResponseSource            `json:"source"              api:"required"`
	JSON              evaluationGetResponseJSON              `json:"-"`
}

// evaluationGetResponseJSON contains the JSON metadata for the struct
// [EvaluationGetResponse]
type evaluationGetResponseJSON struct {
	Attributes        apijson.Field
	EvaluationID      apijson.Field
	Name              apijson.Field
	Namespace         apijson.Field
	PrimaryTargetKind apijson.Field
	ScopeRef          apijson.Field
	Source            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *EvaluationGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGetResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type EvaluationGetResponseNamespace string

const (
	EvaluationGetResponseNamespaceWandb EvaluationGetResponseNamespace = "wandb"
)

func (r EvaluationGetResponseNamespace) IsKnown() bool {
	switch r {
	case EvaluationGetResponseNamespaceWandb:
		return true
	}
	return false
}

type EvaluationGetResponsePrimaryTargetKind string

const (
	EvaluationGetResponsePrimaryTargetKindCase       EvaluationGetResponsePrimaryTargetKind = "case"
	EvaluationGetResponsePrimaryTargetKindTrajectory EvaluationGetResponsePrimaryTargetKind = "trajectory"
)

func (r EvaluationGetResponsePrimaryTargetKind) IsKnown() bool {
	switch r {
	case EvaluationGetResponsePrimaryTargetKindCase, EvaluationGetResponsePrimaryTargetKindTrajectory:
		return true
	}
	return false
}

type EvaluationGetResponseSource struct {
	Kind             EvaluationGetResponseSourceKind `json:"kind"               api:"required"`
	DatasetID        string                          `json:"dataset_id"                        format:"uuid"`
	DatasetVersionID string                          `json:"dataset_version_id"                format:"uuid"`
	JSON             evaluationGetResponseSourceJSON `json:"-"`
	union            EvaluationGetResponseSourceUnion
}

// evaluationGetResponseSourceJSON contains the JSON metadata for the struct
// [EvaluationGetResponseSource]
type evaluationGetResponseSourceJSON struct {
	Kind             apijson.Field
	DatasetID        apijson.Field
	DatasetVersionID apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r evaluationGetResponseSourceJSON) RawJSON() string {
	return r.raw
}

func (r *EvaluationGetResponseSource) UnmarshalJSON(data []byte) (err error) {
	*r = EvaluationGetResponseSource{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [EvaluationGetResponseSourceUnion] interface which you can
// cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [EvaluationGetResponseSourceFixedEvaluationSource],
// [EvaluationGetResponseSourceLiveEvaluationSource].
func (r EvaluationGetResponseSource) AsUnion() EvaluationGetResponseSourceUnion {
	return r.union
}

// Union satisfied by [EvaluationGetResponseSourceFixedEvaluationSource] or
// [EvaluationGetResponseSourceLiveEvaluationSource].
type EvaluationGetResponseSourceUnion interface {
	implementsEvaluationGetResponseSource()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*EvaluationGetResponseSourceUnion)(nil)).Elem(),
		"kind",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationGetResponseSourceFixedEvaluationSource{}),
			DiscriminatorValue: "fixed",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(EvaluationGetResponseSourceLiveEvaluationSource{}),
			DiscriminatorValue: "live",
		},
	)
}

type EvaluationGetResponseSourceFixedEvaluationSource struct {
	DatasetVersionID string                                               `json:"dataset_version_id" api:"required" format:"uuid"`
	Kind             EvaluationGetResponseSourceFixedEvaluationSourceKind `json:"kind"               api:"required"`
	JSON             evaluationGetResponseSourceFixedEvaluationSourceJSON `json:"-"`
}

// evaluationGetResponseSourceFixedEvaluationSourceJSON contains the JSON metadata
// for the struct [EvaluationGetResponseSourceFixedEvaluationSource]
type evaluationGetResponseSourceFixedEvaluationSourceJSON struct {
	DatasetVersionID apijson.Field
	Kind             apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *EvaluationGetResponseSourceFixedEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGetResponseSourceFixedEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationGetResponseSourceFixedEvaluationSource) implementsEvaluationGetResponseSource() {}

type EvaluationGetResponseSourceFixedEvaluationSourceKind string

const (
	EvaluationGetResponseSourceFixedEvaluationSourceKindFixed EvaluationGetResponseSourceFixedEvaluationSourceKind = "fixed"
)

func (r EvaluationGetResponseSourceFixedEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationGetResponseSourceFixedEvaluationSourceKindFixed:
		return true
	}
	return false
}

type EvaluationGetResponseSourceLiveEvaluationSource struct {
	DatasetID string                                              `json:"dataset_id" api:"required" format:"uuid"`
	Kind      EvaluationGetResponseSourceLiveEvaluationSourceKind `json:"kind"       api:"required"`
	JSON      evaluationGetResponseSourceLiveEvaluationSourceJSON `json:"-"`
}

// evaluationGetResponseSourceLiveEvaluationSourceJSON contains the JSON metadata
// for the struct [EvaluationGetResponseSourceLiveEvaluationSource]
type evaluationGetResponseSourceLiveEvaluationSourceJSON struct {
	DatasetID   apijson.Field
	Kind        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationGetResponseSourceLiveEvaluationSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGetResponseSourceLiveEvaluationSourceJSON) RawJSON() string {
	return r.raw
}

func (r EvaluationGetResponseSourceLiveEvaluationSource) implementsEvaluationGetResponseSource() {}

type EvaluationGetResponseSourceLiveEvaluationSourceKind string

const (
	EvaluationGetResponseSourceLiveEvaluationSourceKindLive EvaluationGetResponseSourceLiveEvaluationSourceKind = "live"
)

func (r EvaluationGetResponseSourceLiveEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationGetResponseSourceLiveEvaluationSourceKindLive:
		return true
	}
	return false
}

type EvaluationGetResponseSourceKind string

const (
	EvaluationGetResponseSourceKindFixed EvaluationGetResponseSourceKind = "fixed"
	EvaluationGetResponseSourceKindLive  EvaluationGetResponseSourceKind = "live"
)

func (r EvaluationGetResponseSourceKind) IsKnown() bool {
	switch r {
	case EvaluationGetResponseSourceKindFixed, EvaluationGetResponseSourceKindLive:
		return true
	}
	return false
}

type EvaluationGroupResponse struct {
	// Groups across every page.
	GroupCount int64                          `json:"group_count" api:"required"`
	Groups     []EvaluationGroupResponseGroup `json:"groups"      api:"required"`
	// Sum of every group's run_count. It exceeds run_count when runs join several
	// groups.
	MembershipCount int64 `json:"membership_count" api:"required"`
	// How many metric names a request without metrics leaves out. It exceeds the
	// length of omitted_metrics when more than 1,000 are left out. 0 when the request
	// names metrics.
	OmittedMetricCount int64 `json:"omitted_metric_count" api:"required"`
	// The first 1,000 metric names that a request without metrics leaves out, in
	// ascending order. Empty when the request names metrics.
	OmittedMetrics []string `json:"omitted_metrics" api:"required"`
	// Publication cutoff of the metric values. Later pages of one read keep the first
	// page's.
	PublishedCommitID int64 `json:"published_commit_id" api:"required"`
	// Runs that match the filters.
	RunCount   int64                       `json:"run_count"   api:"required"`
	NextCursor string                      `json:"next_cursor"`
	JSON       evaluationGroupResponseJSON `json:"-"`
}

// evaluationGroupResponseJSON contains the JSON metadata for the struct
// [EvaluationGroupResponse]
type evaluationGroupResponseJSON struct {
	GroupCount         apijson.Field
	Groups             apijson.Field
	MembershipCount    apijson.Field
	OmittedMetricCount apijson.Field
	OmittedMetrics     apijson.Field
	PublishedCommitID  apijson.Field
	RunCount           apijson.Field
	NextCursor         apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *EvaluationGroupResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseJSON) RawJSON() string {
	return r.raw
}

type EvaluationGroupResponseGroup struct {
	// Source Datasets of the group's runs, in ascending ID order. More than one means
	// the group mixes benchmarks.
	DatasetIDs []string `json:"dataset_ids" api:"required" format:"uuid"`
	// The group's value: a string, number, or boolean, or null for the No value group.
	// model groups by subject name, and dataset groups by Dataset ID.
	Key interface{} `json:"key" api:"required"`
	// The group's first 100 runs in sort order. run_count counts them all.
	MemberEvaluationIDs []string `json:"member_evaluation_ids" api:"required" format:"uuid"`
	// The runs of member_evaluation_ids, in the same order, with each run's own values
	// of the response's Score metrics.
	Members []EvaluationGroupResponseGroupsMember `json:"members" api:"required"`
	// Aggregated Score and reported metrics by name. A run's value of a Score metric
	// is the mean of its targets' newest Scores, with true as 1 and false as 0. Its
	// value of a reported metric is its number value without a subject, or else its
	// value for its first subject in name order, or, when grouping by model, its value
	// for the group's subject.
	Metrics map[string]EvaluationGroupResponseGroupsMetric `json:"metrics" api:"required"`
	// Runs in the group.
	RunCount int64                            `json:"run_count" api:"required"`
	JSON     evaluationGroupResponseGroupJSON `json:"-"`
}

// evaluationGroupResponseGroupJSON contains the JSON metadata for the struct
// [EvaluationGroupResponseGroup]
type evaluationGroupResponseGroupJSON struct {
	DatasetIDs          apijson.Field
	Key                 apijson.Field
	MemberEvaluationIDs apijson.Field
	Members             apijson.Field
	Metrics             apijson.Field
	RunCount            apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupJSON) RawJSON() string {
	return r.raw
}

type EvaluationGroupResponseGroupsMember struct {
	EvaluationID string `json:"evaluation_id" api:"required" format:"uuid"`
	// The run's value and target counts of each Score metric of the response that it
	// has, by name. Reported metrics are not repeated here. Under pooled weighting, a
	// run that scorer_versions leaves out of a metric, counted in left_out_runs, has
	// no entry for it.
	Metrics map[string]EvaluationGroupResponseGroupsMembersMetric `json:"metrics" api:"required"`
	JSON    evaluationGroupResponseGroupsMemberJSON               `json:"-"`
}

// evaluationGroupResponseGroupsMemberJSON contains the JSON metadata for the
// struct [EvaluationGroupResponseGroupsMember]
type evaluationGroupResponseGroupsMemberJSON struct {
	EvaluationID apijson.Field
	Metrics      apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroupsMember) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupsMemberJSON) RawJSON() string {
	return r.raw
}

type EvaluationGroupResponseGroupsMembersMetric struct {
	// The run's targets with a non-null newest Score.
	Scored int64 `json:"scored" api:"required"`
	// The run's targets, scored or not.
	Total int64 `json:"total" api:"required"`
	// The mean of the run's targets' newest Scores, with true as 1 and false as 0, or
	// null when none is scored.
	Value float64                                        `json:"value" api:"required,nullable"`
	JSON  evaluationGroupResponseGroupsMembersMetricJSON `json:"-"`
}

// evaluationGroupResponseGroupsMembersMetricJSON contains the JSON metadata for
// the struct [EvaluationGroupResponseGroupsMembersMetric]
type evaluationGroupResponseGroupsMembersMetricJSON struct {
	Scored      apijson.Field
	Total       apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroupsMembersMetric) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupsMembersMetricJSON) RawJSON() string {
	return r.raw
}

type EvaluationGroupResponseGroupsMetric struct {
	// Largest run value, or null when the group has none. Under pooled weighting, only
	// the pooled runs count.
	Max float64 `json:"max" api:"required,nullable"`
	// How the value weights runs. equal counts each run once. pooled weights the
	// group's distinct Scores, so a run with more scored targets weighs more and a
	// Score several runs share counts once. mixed_value_types and not_poolable give no
	// value. Under pooled weighting, min, max, and stddev of a Score metric stay equal
	// over the pooled runs, because a run's Score state holds its scored count and
	// Score sum, not the spread of its Scores.
	Method EvaluationGroupResponseGroupsMetricsMethod `json:"method" api:"required"`
	// Smallest run value, or null when the group has none. Under pooled weighting,
	// only the pooled runs count.
	Min float64 `json:"min" api:"required,nullable"`
	// Runs in the group that have a value of the metric. Under pooled weighting, only
	// the pooled runs of a Score metric count, and a not_poolable metric counts the
	// runs that report a number for it.
	RunCount int64 `json:"run_count" api:"required"`
	// Sample standard deviation of the run values, or null for fewer than two. Under
	// pooled weighting, only the pooled runs count.
	Stddev float64 `json:"stddev" api:"required,nullable"`
	// The group's aggregation of its runs' values, or null when it has none. A count
	// is 0 then. A run's value of a Score metric is the mean of its targets' newest
	// Scores, with true as 1 and false as 0. A pooled value is the mean or sum of the
	// pooled runs' scored targets, or for count the number of those targets. It is
	// null for mixed_value_types and not_poolable.
	Value float64 `json:"value" api:"required,nullable"`
	// For a Score metric under pooled weighting, runs that select its Scorer with
	// another scorer version than the one scorer_versions chooses, or 0 when none is
	// chosen. Absent for mixed_value_types, for reported metrics, and under equal
	// weighting.
	LeftOutRuns int64 `json:"left_out_runs"`
	// For a Score metric, the largest number of scored targets in one of those runs.
	MaxScored int64 `json:"max_scored"`
	// For a Score metric, the smallest number of scored targets in one of those runs.
	// It differs from max_scored when the runs are uneven.
	MinScored int64 `json:"min_scored"`
	// For a Score metric, the targets with a non-null newest Score across the group's
	// runs that select its Scorer. Under pooled weighting, only the pooled runs count,
	// unless the method is mixed_value_types.
	Scored int64 `json:"scored"`
	// For a Score metric, the targets of the group's runs that select its Scorer,
	// scored or not: the Cases of a run on Cases and the Trajectories of a run on
	// Trajectories, children included. A group with both kinds of run adds them
	// together. Under pooled weighting, only the pooled runs count, unless the method
	// is mixed_value_types.
	Total int64 `json:"total"`
	// For a Score metric when the request names unscored_reason_field, the unscored
	// targets counted by that field's value, most first.
	UnscoredReasons []EvaluationGroupResponseGroupsMetricsUnscoredReason `json:"unscored_reasons"`
	// Under pooled weighting, the scorer versions a Score metric's runs in the group
	// select, with the runs on each, most runs first, when they select more than one.
	// Without a chosen scorer version, these are the versions the value combines.
	Versions []EvaluationGroupResponseGroupsMetricsVersion `json:"versions"`
	JSON     evaluationGroupResponseGroupsMetricJSON       `json:"-"`
}

// evaluationGroupResponseGroupsMetricJSON contains the JSON metadata for the
// struct [EvaluationGroupResponseGroupsMetric]
type evaluationGroupResponseGroupsMetricJSON struct {
	Max             apijson.Field
	Method          apijson.Field
	Min             apijson.Field
	RunCount        apijson.Field
	Stddev          apijson.Field
	Value           apijson.Field
	LeftOutRuns     apijson.Field
	MaxScored       apijson.Field
	MinScored       apijson.Field
	Scored          apijson.Field
	Total           apijson.Field
	UnscoredReasons apijson.Field
	Versions        apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroupsMetric) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupsMetricJSON) RawJSON() string {
	return r.raw
}

// How the value weights runs. equal counts each run once. pooled weights the
// group's distinct Scores, so a run with more scored targets weighs more and a
// Score several runs share counts once. mixed_value_types and not_poolable give no
// value. Under pooled weighting, min, max, and stddev of a Score metric stay equal
// over the pooled runs, because a run's Score state holds its scored count and
// Score sum, not the spread of its Scores.
type EvaluationGroupResponseGroupsMetricsMethod string

const (
	EvaluationGroupResponseGroupsMetricsMethodEqual           EvaluationGroupResponseGroupsMetricsMethod = "equal"
	EvaluationGroupResponseGroupsMetricsMethodPooled          EvaluationGroupResponseGroupsMetricsMethod = "pooled"
	EvaluationGroupResponseGroupsMetricsMethodMixedValueTypes EvaluationGroupResponseGroupsMetricsMethod = "mixed_value_types"
	EvaluationGroupResponseGroupsMetricsMethodNotPoolable     EvaluationGroupResponseGroupsMetricsMethod = "not_poolable"
)

func (r EvaluationGroupResponseGroupsMetricsMethod) IsKnown() bool {
	switch r {
	case EvaluationGroupResponseGroupsMetricsMethodEqual,
		EvaluationGroupResponseGroupsMetricsMethodPooled,
		EvaluationGroupResponseGroupsMetricsMethodMixedValueTypes,
		EvaluationGroupResponseGroupsMetricsMethodNotPoolable:
		return true
	}
	return false
}

type EvaluationGroupResponseGroupsMetricsUnscoredReason struct {
	// Unscored targets with this value.
	Count int64 `json:"count" api:"required"`
	// The reason field's value: a string, number, or boolean, or null for a target
	// without one.
	Value interface{}                                            `json:"value" api:"required"`
	JSON  evaluationGroupResponseGroupsMetricsUnscoredReasonJSON `json:"-"`
}

// evaluationGroupResponseGroupsMetricsUnscoredReasonJSON contains the JSON
// metadata for the struct [EvaluationGroupResponseGroupsMetricsUnscoredReason]
type evaluationGroupResponseGroupsMetricsUnscoredReasonJSON struct {
	Count       apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroupsMetricsUnscoredReason) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupsMetricsUnscoredReasonJSON) RawJSON() string {
	return r.raw
}

type EvaluationGroupResponseGroupsMetricsVersion struct {
	// Runs in the group that select this scorer version for the metric.
	RunCount        int64                                           `json:"run_count"         api:"required"`
	ScorerVersionID string                                          `json:"scorer_version_id" api:"required" format:"uuid"`
	JSON            evaluationGroupResponseGroupsMetricsVersionJSON `json:"-"`
}

// evaluationGroupResponseGroupsMetricsVersionJSON contains the JSON metadata for
// the struct [EvaluationGroupResponseGroupsMetricsVersion]
type evaluationGroupResponseGroupsMetricsVersionJSON struct {
	RunCount        apijson.Field
	ScorerVersionID apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *EvaluationGroupResponseGroupsMetricsVersion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationGroupResponseGroupsMetricsVersionJSON) RawJSON() string {
	return r.raw
}

type EvaluationLogResponse struct {
	// One case ID per result, in request order. Repeated example keys for the same
	// variant within one request reuse the same ID.
	CaseIDs []string `json:"case_ids" api:"required" format:"uuid"`
	// All returned cases and scores are published at or before this commit.
	CommitID int64 `json:"commit_id" api:"required"`
	// Score IDs in result order, then lexicographic scorer-name order within each
	// result.
	ScoreIDs []string                  `json:"score_ids" api:"required" format:"uuid"`
	JSON     evaluationLogResponseJSON `json:"-"`
}

// evaluationLogResponseJSON contains the JSON metadata for the struct
// [EvaluationLogResponse]
type evaluationLogResponseJSON struct {
	CaseIDs     apijson.Field
	CommitID    apijson.Field
	ScoreIDs    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationLogResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationLogResponseJSON) RawJSON() string {
	return r.raw
}

type EvaluationNewParams struct {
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
	Name    param.Field[string] `                api:"required" json:"name"`
	// Metadata object of at most 16384 canonical JSON bytes. Every number must fit in
	// a 64-bit float.
	Attributes param.Field[map[string]interface{}] `json:"attributes"`
	// Which rows this evaluation lists. A case evaluation supports evaluation rows,
	// row comparisons, and eval tables. A trajectory evaluation supports trajectory
	// rows. Saved queries choose their own target_kind and run on either.
	PrimaryTargetKind param.Field[EvaluationNewParamsPrimaryTargetKind] `json:"primary_target_kind"`
	// Omit to create an empty live Dataset for this Evaluation.
	Source param.Field[EvaluationNewParamsSourceUnion] `json:"source"`
}

func (r EvaluationNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Which rows this evaluation lists. A case evaluation supports evaluation rows,
// row comparisons, and eval tables. A trajectory evaluation supports trajectory
// rows. Saved queries choose their own target_kind and run on either.
type EvaluationNewParamsPrimaryTargetKind string

const (
	EvaluationNewParamsPrimaryTargetKindCase       EvaluationNewParamsPrimaryTargetKind = "case"
	EvaluationNewParamsPrimaryTargetKindTrajectory EvaluationNewParamsPrimaryTargetKind = "trajectory"
)

func (r EvaluationNewParamsPrimaryTargetKind) IsKnown() bool {
	switch r {
	case EvaluationNewParamsPrimaryTargetKindCase, EvaluationNewParamsPrimaryTargetKindTrajectory:
		return true
	}
	return false
}

// Omit to create an empty live Dataset for this Evaluation.
type EvaluationNewParamsSource struct {
	Kind             param.Field[EvaluationNewParamsSourceKind] `json:"kind"               api:"required"`
	DatasetID        param.Field[string]                        `json:"dataset_id"                        format:"uuid"`
	DatasetVersionID param.Field[string]                        `json:"dataset_version_id"                format:"uuid"`
}

func (r EvaluationNewParamsSource) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r EvaluationNewParamsSource) implementsEvaluationNewParamsSourceUnion() {}

// Omit to create an empty live Dataset for this Evaluation.
//
// Satisfied by [EvaluationNewParamsSourceFixedEvaluationSource],
// [EvaluationNewParamsSourceLiveEvaluationSource], [EvaluationNewParamsSource].
type EvaluationNewParamsSourceUnion interface {
	implementsEvaluationNewParamsSourceUnion()
}

type EvaluationNewParamsSourceFixedEvaluationSource struct {
	DatasetVersionID param.Field[string]                                             `json:"dataset_version_id" api:"required" format:"uuid"`
	Kind             param.Field[EvaluationNewParamsSourceFixedEvaluationSourceKind] `json:"kind"               api:"required"`
}

func (r EvaluationNewParamsSourceFixedEvaluationSource) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r EvaluationNewParamsSourceFixedEvaluationSource) implementsEvaluationNewParamsSourceUnion() {}

type EvaluationNewParamsSourceFixedEvaluationSourceKind string

const (
	EvaluationNewParamsSourceFixedEvaluationSourceKindFixed EvaluationNewParamsSourceFixedEvaluationSourceKind = "fixed"
)

func (r EvaluationNewParamsSourceFixedEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewParamsSourceFixedEvaluationSourceKindFixed:
		return true
	}
	return false
}

type EvaluationNewParamsSourceLiveEvaluationSource struct {
	DatasetID param.Field[string]                                            `json:"dataset_id" api:"required" format:"uuid"`
	Kind      param.Field[EvaluationNewParamsSourceLiveEvaluationSourceKind] `json:"kind"       api:"required"`
}

func (r EvaluationNewParamsSourceLiveEvaluationSource) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r EvaluationNewParamsSourceLiveEvaluationSource) implementsEvaluationNewParamsSourceUnion() {}

type EvaluationNewParamsSourceLiveEvaluationSourceKind string

const (
	EvaluationNewParamsSourceLiveEvaluationSourceKindLive EvaluationNewParamsSourceLiveEvaluationSourceKind = "live"
)

func (r EvaluationNewParamsSourceLiveEvaluationSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewParamsSourceLiveEvaluationSourceKindLive:
		return true
	}
	return false
}

type EvaluationNewParamsSourceKind string

const (
	EvaluationNewParamsSourceKindFixed EvaluationNewParamsSourceKind = "fixed"
	EvaluationNewParamsSourceKindLive  EvaluationNewParamsSourceKind = "live"
)

func (r EvaluationNewParamsSourceKind) IsKnown() bool {
	switch r {
	case EvaluationNewParamsSourceKindFixed, EvaluationNewParamsSourceKindLive:
		return true
	}
	return false
}

type EvaluationUpdateParams struct {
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
	// Replaces the attributes as a whole object. Omit to keep them.
	Attributes param.Field[map[string]interface{}] `json:"attributes"`
	// Replaces the name. Omit to keep it.
	Name param.Field[string] `json:"name"`
}

func (r EvaluationUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EvaluationListParams struct {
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
	// Return evaluations created strictly after this RFC 3339 timestamp, whose UTC
	// year must be between 1000 and 9999.
	CreatedAfter param.Field[time.Time] `query:"created_after" format:"date-time"`
	// Return evaluations created strictly before this RFC 3339 timestamp, whose UTC
	// year must be between 1000 and 9999.
	CreatedBefore param.Field[time.Time] `query:"created_before" format:"date-time"`
	// Return evaluations created within this ISO 8601 day duration before the first
	// page's request time, from P1D to P366D, such as P7D.
	CreatedWithin param.Field[string] `query:"created_within"`
	// The previous response's next_cursor value. Omit for the first page.
	Cursor param.Field[string] `query:"cursor"`
	// Return evaluations sourced from this Dataset, including live sources and fixed
	// versions of the Dataset.
	DatasetID param.Field[string] `query:"dataset_id" format:"uuid"`
	// Comma-separated Dataset IDs. Return evaluations sourced from any of these
	// Datasets, including live sources and fixed versions. An ID that names no Dataset
	// in the scope returns 404, and a repeated dataset_ids parameter returns 422.
	DatasetIDs param.Field[[]string] `query:"dataset_ids" format:"uuid"`
	// Attribute filter over a.<key> columns, with attributes.<key> as an alias and
	// JSON-quoted keys such as a."prompt version". Each comparison takes a JSON
	// string, number, boolean, or null. = keeps evaluations whose attribute is exactly
	// the value, and != keeps the rest, including evaluations without that value. A
	// list never equals a single value, so = skips an evaluation whose attribute is a
	// list and != keeps it. a.<key> = null keeps evaluations whose attribute is
	// missing or null, or holds a value the index does not hold, which counts as no
	// value: an object, a string longer than 1,024 characters, an empty list, a list
	// of more than 1,000 elements, or a list without a string, number, or boolean
	// element. != null keeps the rest. <, <=, >, and >= compare numbers or strings of
	// the same type and skip lists. Numbers compare as 64-bit floats, so integers
	// above 2^53 that round to the same float compare equal. : keeps evaluations whose
	// attribute equals the value or holds it as a list element. In a string compared
	// with = or !=, _ matches any run of characters, and \* and \\ match a literal _
	// and \. Join comparisons with AND or OR, using parentheses to mix them, and
	// negate one with NOT or -. A filter has at most 100 comparisons and 64 KiB of
	// JSON values.
	Filter param.Field[string] `query:"filter"`
	// Maximum number of results to return in one page.
	Limit param.Field[int64] `query:"limit"`
	// Return only evaluations with exactly this name, including evaluation tables.
	Name param.Field[string] `query:"name"`
	// Return only evaluations whose name contains this text, ignoring case.
	NameContains param.Field[string] `query:"name_contains"`
	// Return only evaluations created by the authenticated user. Evaluations without
	// recorded creator attribution do not match. Requires the creator metadata schema.
	OwnOnly param.Field[bool] `query:"own_only"`
	// Comma-separated tags in one parameter. Return only evaluations whose tags
	// attribute equals or contains at least one of them. Each tag is 1 to 256
	// characters of valid UTF-8. A tag that contains a comma cannot be filtered on,
	// and a repeated tags parameter returns 422. While attribute index reads are on,
	// an evaluation whose tags attribute is a list of more than 1,000 elements matches
	// no tag.
	Tags param.Field[[]string] `query:"tags"`
}

// URLQuery serializes [EvaluationListParams]'s query parameters as `url.Values`.
func (r EvaluationListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type EvaluationDeleteParams struct {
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

type EvaluationGetParams struct {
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

type EvaluationGroupParams struct {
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
	// Field to group by: dataset for the source Dataset, model for the reported metric
	// subject, tag for each element of the tags attribute, or a.<key> for a run
	// attribute, with attributes.<key> as an alias and JSON-quoted keys such as
	// a."prompt version". A list attribute puts a run in one group per distinct
	// element. A run without the attribute, with null, or with a value the attribute
	// index does not hold, which is an object, a string longer than 1,024 characters,
	// an empty list, a list of more than 1,000 elements, or a list without a string,
	// number, or boolean element, joins the No value group, whose key is null. Object
	// and list elements of a list are ignored.
	GroupBy param.Field[string] `json:"group_by" api:"required"`
	// How each group combines its runs' values of a metric. count counts the runs that
	// report a number for it, and stddev is the sample standard deviation. Under
	// pooled weighting, count of a Score metric adds the scored targets of the pooled
	// runs.
	Aggregation param.Field[EvaluationGroupParamsAggregation] `json:"aggregation"`
	// The previous response's next_cursor value. Omit for the first page.
	Cursor param.Field[string] `json:"cursor"`
	// Run filters, matched as list-evaluations matches its parameters of the same
	// names.
	Filters param.Field[EvaluationGroupParamsFilters] `json:"filters"`
	// Maximum number of results to return in one page.
	Limit param.Field[int64] `json:"limit"`
	// Metric names to aggregate. A name is a Score metric when a run selects an
	// integer, number, or boolean Scorer of that name that accepts the run's primary
	// target kind, and a Score metric wins over a reported metric of the same name.
	// Otherwise it names a reported metric. Omit to aggregate the first 10 of the
	// Score metrics and then the metrics reported as a number, each in ascending name
	// order, and the sort metric and the scorer_versions names when they are among the
	// others. omitted_metrics and omitted_metric_count then list and count the rest. A
	// sort column other than key must be one of these names.
	Metrics param.Field[[]string] `json:"metrics"`
	// Scorer version to pool, by Score metric name, which narrows the metric to the
	// runs that select it and counts the others in left_out_runs. Requires pooled
	// weighting. A name that is not a Score metric of the matching runs returns 400. A
	// version that no matching run selects leaves each group with no value for the
	// metric, or 0 with the count aggregation, and counts the group's runs that select
	// a Scorer of that name in left_out_runs. When metrics is set, each name must be
	// one of them.
	ScorerVersions param.Field[map[string]string] `json:"scorer_versions" format:"uuid"`
	// Orders groups by key, their key value, or by a metric's aggregated value.
	// Members of each group follow the same metric. Groups and members without a value
	// of the metric come after those with one. Omit to order groups by key ascending.
	Sort param.Field[EvaluationGroupParamsSort] `json:"sort"`
	// Case output field, written o.<name>, whose value says why a target is unscored,
	// such as o.exception_type. Each Score metric then breaks its unscored targets
	// down by that field's value, read from the Case of a run on Cases or from the
	// root Case of a Trajectory. A run whose Dataset has no such field counts them
	// under null.
	UnscoredReasonField param.Field[string] `json:"unscored_reason_field"`
	// How a group weights its runs. equal counts each run once. pooled adds up the
	// scored targets of a Score metric's runs, so a run with more scored targets
	// weighs more, and returns no value for a reported metric, whose method is
	// not_poolable. A pooled Score metric pools every run whose Scorer of that name
	// has the same value type, whatever its scorer version, with integer and number as
	// one type, so runs that each register their own Scorer by name pool together.
	// When its runs select both a numeric and a boolean Scorer of that name and
	// scorer_versions chooses none, its method is mixed_value_types. Scores belong to
	// a target and a scorer version, so a group counts each such Score once, even when
	// several of its runs select that scorer version on the same Dataset: count, sum,
	// scored, total, unscored_reasons, and the mean read as if one run had scored
	// those targets.
	Weighting param.Field[EvaluationGroupParamsWeighting] `json:"weighting"`
}

func (r EvaluationGroupParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// How each group combines its runs' values of a metric. count counts the runs that
// report a number for it, and stddev is the sample standard deviation. Under
// pooled weighting, count of a Score metric adds the scored targets of the pooled
// runs.
type EvaluationGroupParamsAggregation string

const (
	EvaluationGroupParamsAggregationMean   EvaluationGroupParamsAggregation = "mean"
	EvaluationGroupParamsAggregationSum    EvaluationGroupParamsAggregation = "sum"
	EvaluationGroupParamsAggregationMin    EvaluationGroupParamsAggregation = "min"
	EvaluationGroupParamsAggregationMax    EvaluationGroupParamsAggregation = "max"
	EvaluationGroupParamsAggregationCount  EvaluationGroupParamsAggregation = "count"
	EvaluationGroupParamsAggregationStddev EvaluationGroupParamsAggregation = "stddev"
)

func (r EvaluationGroupParamsAggregation) IsKnown() bool {
	switch r {
	case EvaluationGroupParamsAggregationMean,
		EvaluationGroupParamsAggregationSum,
		EvaluationGroupParamsAggregationMin,
		EvaluationGroupParamsAggregationMax,
		EvaluationGroupParamsAggregationCount,
		EvaluationGroupParamsAggregationStddev:
		return true
	}
	return false
}

// Run filters, matched as list-evaluations matches its parameters of the same
// names.
type EvaluationGroupParamsFilters struct {
	// Keep evaluations created strictly after this timestamp, whose UTC year must be
	// between 1000 and 9999.
	CreatedAfter param.Field[time.Time] `json:"created_after" format:"date-time"`
	// Keep evaluations created strictly before this timestamp, whose UTC year must be
	// between 1000 and 9999. Must be later than created_after.
	CreatedBefore param.Field[time.Time] `json:"created_before" format:"date-time"`
	// Keep evaluations created within this ISO 8601 day duration before the first
	// page's request time, from P1D to P366D, such as P7D. Cannot be combined with
	// created_after or created_before.
	CreatedWithin param.Field[string] `json:"created_within"`
	// Keep evaluations sourced from any of these Datasets, including live sources and
	// fixed versions. An ID that names no Dataset in the scope returns 404.
	DatasetIDs param.Field[[]string] `json:"dataset_ids" format:"uuid"`
	// Attribute filter with the grammar of the list-evaluations filter parameter, such
	// as a.harness = "codex" or a.tools:"web_search". Requires attribute index reads.
	Filter param.Field[string] `json:"filter"`
	// Keep evaluations whose name contains this text, ignoring case.
	NameContains param.Field[string] `json:"name_contains"`
	// Keep only evaluations created by the authenticated user. Evaluations without
	// recorded creator attribution do not match. Requires the creator metadata schema
	// and credentials that identify a W&B user.
	OwnOnly param.Field[bool] `json:"own_only"`
	// Keep evaluations whose tags attribute equals or contains at least one of these
	// tags.
	Tags param.Field[[]string] `json:"tags"`
}

func (r EvaluationGroupParamsFilters) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Orders groups by key, their key value, or by a metric's aggregated value.
// Members of each group follow the same metric. Groups and members without a value
// of the metric come after those with one. Omit to order groups by key ascending.
type EvaluationGroupParamsSort struct {
	// Column identifier to sort by.
	Column param.Field[string] `json:"column" api:"required"`
	// Sort direction.
	Direction param.Field[EvaluationGroupParamsSortDirection] `json:"direction" api:"required"`
}

func (r EvaluationGroupParamsSort) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Sort direction.
type EvaluationGroupParamsSortDirection string

const (
	EvaluationGroupParamsSortDirectionAsc  EvaluationGroupParamsSortDirection = "asc"
	EvaluationGroupParamsSortDirectionDesc EvaluationGroupParamsSortDirection = "desc"
)

func (r EvaluationGroupParamsSortDirection) IsKnown() bool {
	switch r {
	case EvaluationGroupParamsSortDirectionAsc, EvaluationGroupParamsSortDirectionDesc:
		return true
	}
	return false
}

// How a group weights its runs. equal counts each run once. pooled adds up the
// scored targets of a Score metric's runs, so a run with more scored targets
// weighs more, and returns no value for a reported metric, whose method is
// not_poolable. A pooled Score metric pools every run whose Scorer of that name
// has the same value type, whatever its scorer version, with integer and number as
// one type, so runs that each register their own Scorer by name pool together.
// When its runs select both a numeric and a boolean Scorer of that name and
// scorer_versions chooses none, its method is mixed_value_types. Scores belong to
// a target and a scorer version, so a group counts each such Score once, even when
// several of its runs select that scorer version on the same Dataset: count, sum,
// scored, total, unscored_reasons, and the mean read as if one run had scored
// those targets.
type EvaluationGroupParamsWeighting string

const (
	EvaluationGroupParamsWeightingEqual  EvaluationGroupParamsWeighting = "equal"
	EvaluationGroupParamsWeightingPooled EvaluationGroupParamsWeighting = "pooled"
)

func (r EvaluationGroupParamsWeighting) IsKnown() bool {
	switch r {
	case EvaluationGroupParamsWeightingEqual, EvaluationGroupParamsWeightingPooled:
		return true
	}
	return false
}

type EvaluationLogParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID param.Field[string]                      `path:"scope_id" api:"required"`
	Results param.Field[[]EvaluationLogParamsResult] `                api:"required" json:"results"`
	// Model, agent, prompt, or checkpoint shared by these results. Leading and
	// trailing whitespace are not allowed.
	Variant param.Field[string] `json:"variant" api:"required"`
}

func (r EvaluationLogParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EvaluationLogParamsResult struct {
	// Reference to an example in external data. The service does not fetch it. The
	// same key and variant reuse one case while it belongs to the source dataset.
	// Leading and trailing whitespace are not allowed.
	ExampleKey param.Field[string] `json:"example_key" api:"required"`
	// Scores keyed by scorer name. Missing names are inferred and registered. Values
	// must be numbers, booleans, or strings and must match an existing scorer's type.
	// Use an empty object when no scores are supplied. Earlier scores remain
	// unchanged.
	Scores param.Field[map[string]interface{}] `json:"scores" api:"required"`
}

func (r EvaluationLogParamsResult) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
