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

// EvaluationScoreMetricService contains methods and other services that help with
// interacting with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEvaluationScoreMetricService] method instead.
type EvaluationScoreMetricService struct {
	Options []option.RequestOption
}

// NewEvaluationScoreMetricService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEvaluationScoreMetricService(opts ...option.RequestOption) (r *EvaluationScoreMetricService) {
	r = &EvaluationScoreMetricService{}
	r.Options = opts
	return
}

// Reads each requested evaluation's Score metrics at the same scope publication
// cutoff, with the values `group-evaluations` returns for its member runs. This
// operation does not change the evaluations. It returns 404 if any requested
// evaluation is missing, deleted, or outside the scope, and the error details list
// each such evaluation at its position in `evaluation_ids`, such as
// `body.evaluation_ids[3]`.
//
// An evaluation has a Score metric for each integer, number, or boolean Scorer it
// selects that accepts its primary target kind. The value is the mean of the
// newest Scores on its latest data: the targets of its live Dataset head or fixed
// DatasetVersion, Cases or Trajectories with children included, and the newest
// Score per target published by the cutoff. Reported metrics are not returned. Use
// `batch-list-evaluation-metrics` for them.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *EvaluationScoreMetricService) BatchList(
	ctx context.Context,
	params EvaluationScoreMetricBatchListParams,
	opts ...option.RequestOption,
) (res *EvaluationScoreMetricBatchListResponse, err error) {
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
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/evaluations/score-metrics", params.Namespace, params.ScopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type EvaluationScoreMetricBatchListResponse struct {
	// One entry per requested evaluation, in request order, including evaluations with
	// no Score metrics.
	Evaluations []EvaluationScoreMetricBatchListResponseEvaluation `json:"evaluations" api:"required"`
	// Publication cutoff used for every evaluation in the response.
	PublishedCommitID int64                                      `json:"published_commit_id" api:"required"`
	JSON              evaluationScoreMetricBatchListResponseJSON `json:"-"`
}

// evaluationScoreMetricBatchListResponseJSON contains the JSON metadata for the
// struct [EvaluationScoreMetricBatchListResponse]
type evaluationScoreMetricBatchListResponseJSON struct {
	Evaluations       apijson.Field
	PublishedCommitID apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *EvaluationScoreMetricBatchListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationScoreMetricBatchListResponseJSON) RawJSON() string {
	return r.raw
}

type EvaluationScoreMetricBatchListResponseEvaluation struct {
	EvaluationID string `json:"evaluation_id" api:"required" format:"uuid"`
	// The evaluation's value and target counts of each of its Score metrics, by name.
	Metrics map[string]EvaluationScoreMetricBatchListResponseEvaluationsMetric `json:"metrics" api:"required"`
	JSON    evaluationScoreMetricBatchListResponseEvaluationJSON               `json:"-"`
}

// evaluationScoreMetricBatchListResponseEvaluationJSON contains the JSON metadata
// for the struct [EvaluationScoreMetricBatchListResponseEvaluation]
type evaluationScoreMetricBatchListResponseEvaluationJSON struct {
	EvaluationID apijson.Field
	Metrics      apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *EvaluationScoreMetricBatchListResponseEvaluation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationScoreMetricBatchListResponseEvaluationJSON) RawJSON() string {
	return r.raw
}

type EvaluationScoreMetricBatchListResponseEvaluationsMetric struct {
	// The run's targets with a non-null newest Score.
	Scored int64 `json:"scored" api:"required"`
	// The run's targets, scored or not.
	Total int64 `json:"total" api:"required"`
	// The mean of the run's targets' newest Scores, with true as 1 and false as 0, or
	// null when none is scored.
	Value float64                                                     `json:"value" api:"required,nullable"`
	JSON  evaluationScoreMetricBatchListResponseEvaluationsMetricJSON `json:"-"`
}

// evaluationScoreMetricBatchListResponseEvaluationsMetricJSON contains the JSON
// metadata for the struct
// [EvaluationScoreMetricBatchListResponseEvaluationsMetric]
type evaluationScoreMetricBatchListResponseEvaluationsMetricJSON struct {
	Scored      apijson.Field
	Total       apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationScoreMetricBatchListResponseEvaluationsMetric) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationScoreMetricBatchListResponseEvaluationsMetricJSON) RawJSON() string {
	return r.raw
}

type EvaluationScoreMetricBatchListParams struct {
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
	// Unique evaluation IDs in response order.
	EvaluationIDs param.Field[[]string] `json:"evaluation_ids" api:"required" format:"uuid"`
	// Score metric names to return. A name the evaluation has no Score metric of is
	// not returned for it. Omit to return every Score metric of each evaluation.
	Metrics param.Field[[]string] `json:"metrics"`
}

func (r EvaluationScoreMetricBatchListParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
