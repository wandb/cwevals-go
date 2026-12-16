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

// EvaluationProgressService contains methods and other services that help with
// interacting with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEvaluationProgressService] method instead.
type EvaluationProgressService struct {
	Options []option.RequestOption
}

// NewEvaluationProgressService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEvaluationProgressService(opts ...option.RequestOption) (r *EvaluationProgressService) {
	r = &EvaluationProgressService{}
	r.Options = opts
	return
}

// Counts published score cells across a fixed dataset version without listing
// rows. Rewriting a score for the same row and selected scorer version does not
// add another cell. The totals describe score coverage, not whether the evaluation
// is running or has finished.
func (r *EvaluationProgressService) Get(
	ctx context.Context,
	evaluationID string,
	query EvaluationProgressGetParams,
	opts ...option.RequestOption,
) (res *EvaluationProgressGetResponse, err error) {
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
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/evaluations/%s/progress",
		query.Namespace,
		query.ScopeID,
		evaluationID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type EvaluationProgressGetResponse struct {
	// Omitted for live datasets or when there are no rows or eligible scorers.
	Progress EvaluationProgressGetResponseProgress `json:"progress"`
	JSON     evaluationProgressGetResponseJSON     `json:"-"`
}

// evaluationProgressGetResponseJSON contains the JSON metadata for the struct
// [EvaluationProgressGetResponse]
type evaluationProgressGetResponseJSON struct {
	Progress    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationProgressGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationProgressGetResponseJSON) RawJSON() string {
	return r.raw
}

// Omitted for live datasets or when there are no rows or eligible scorers.
type EvaluationProgressGetResponseProgress struct {
	// Cells with a published Score, including explicitly logged nulls.
	ScoredCells int64 `json:"scored_cells" api:"required"`
	// Dataset rows multiplied by the currently selected scorers that accept the
	// evaluation target kind.
	TotalCells int64                                     `json:"total_cells" api:"required"`
	JSON       evaluationProgressGetResponseProgressJSON `json:"-"`
}

// evaluationProgressGetResponseProgressJSON contains the JSON metadata for the
// struct [EvaluationProgressGetResponseProgress]
type evaluationProgressGetResponseProgressJSON struct {
	ScoredCells apijson.Field
	TotalCells  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EvaluationProgressGetResponseProgress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r evaluationProgressGetResponseProgressJSON) RawJSON() string {
	return r.raw
}

type EvaluationProgressGetParams struct {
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
