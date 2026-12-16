// File generated from our OpenAPI spec by Stainless.

package cwevals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/wandb/cwevals-go/internal/apijson"
	"github.com/wandb/cwevals-go/internal/apiquery"
	"github.com/wandb/cwevals-go/internal/param"
	"github.com/wandb/cwevals-go/internal/requestconfig"
	"github.com/wandb/cwevals-go/option"
)

// ScoringPassService contains methods and other services that help with
// interacting with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewScoringPassService] method instead.
type ScoringPassService struct {
	Options []option.RequestOption
}

// NewScoringPassService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewScoringPassService(opts ...option.RequestOption) (r *ScoringPassService) {
	r = &ScoringPassService{}
	r.Options = opts
	return
}

// Freezes the selected Cases and one Scorer version against a published Case
// Evaluation version. The caller runs the scorer and reports outcomes. The source
// version and its Scores are unchanged.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *ScoringPassService) New(
	ctx context.Context,
	evaluationVersionID string,
	params ScoringPassNewParams,
	opts ...option.RequestOption,
) (res *ScoringPassNewResponse, err error) {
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
	if evaluationVersionID == "" {
		err = errors.New("missing required evaluation_version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/evaluation-versions/%s/scoring-passes",
		params.Namespace,
		params.ScopeID,
		evaluationVersionID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Lists up to 100 passes created from this Evaluation version with their
// publication progress.
func (r *ScoringPassService) List(
	ctx context.Context,
	evaluationVersionID string,
	params ScoringPassListParams,
	opts ...option.RequestOption,
) (res *ScoringPassListResponse, err error) {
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
	if evaluationVersionID == "" {
		err = errors.New("missing required evaluation_version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/evaluation-versions/%s/scoring-passes",
		params.Namespace,
		params.ScopeID,
		evaluationVersionID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Closes an open pass with no live result publication. Existing outcomes remain
// readable and the pass cannot be compared.
func (r *ScoringPassService) Cancel(
	ctx context.Context,
	scoringPassID string,
	body ScoringPassCancelParams,
	opts ...option.RequestOption,
) (res *ScoringPassCancelResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&body.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&body.ScopeID, precfg.ScopeID)
	if body.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if body.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	if scoringPassID == "" {
		err = errors.New("missing required scoring_pass_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/scoring-passes/%s/cancel",
		body.Namespace,
		body.ScopeID,
		scoringPassID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Compares two ordered sides from this source Evaluation version. At least one
// side must be a sealed pass. Rows are the union of the pass selections, ordered
// by Case ID. Each side uses only its own pinned Scores. Summaries cover the
// entire union, not just this page.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *ScoringPassService) Compare(
	ctx context.Context,
	evaluationVersionID string,
	params ScoringPassCompareParams,
	opts ...option.RequestOption,
) (res *ScoringPassCompareResponse, err error) {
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
	if evaluationVersionID == "" {
		err = errors.New("missing required evaluation_version_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/evaluation-versions/%s/scoring-passes/compare",
		params.Namespace,
		params.ScopeID,
		evaluationVersionID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns the frozen manifest metadata and current publication progress.
func (r *ScoringPassService) Get(
	ctx context.Context,
	scoringPassID string,
	query ScoringPassGetParams,
	opts ...option.RequestOption,
) (res *ScoringPassGetResponse, err error) {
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
	if scoringPassID == "" {
		err = errors.New("missing required scoring_pass_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/scoring-passes/%s", query.Namespace, query.ScopeID, scoringPassID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns up to 100 selected Cases with retained context and pass outcomes.
// Omitted and explicit top-level null input or output cannot be distinguished, so
// a required root at null has presence_unknown. Source Scores never fill pass
// gaps.
func (r *ScoringPassService) ListItems(
	ctx context.Context,
	scoringPassID string,
	params ScoringPassListItemsParams,
	opts ...option.RequestOption,
) (res *ScoringPassListItemsResponse, err error) {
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
	if scoringPassID == "" {
		err = errors.New("missing required scoring_pass_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/scoring-passes/%s/items",
		params.Namespace,
		params.ScopeID,
		scoringPassID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Records terminal outcomes for selected Cases in an open pass. A batch that names
// a Case that already has an outcome fails with 409 and records nothing. A skip or
// error has a reason and no score. After a retryable error, submit the same body
// and Idempotency-Key.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *ScoringPassService) RecordResults(
	ctx context.Context,
	scoringPassID string,
	params ScoringPassRecordResultsParams,
	opts ...option.RequestOption,
) (res *ScoringPassRecordResultsResponse, err error) {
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
	if scoringPassID == "" {
		err = errors.New("missing required scoring_pass_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/scoring-passes/%s/results",
		params.Namespace,
		params.ScopeID,
		scoringPassID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Seals an open pass when every selected Case has a published terminal outcome.
func (r *ScoringPassService) Seal(
	ctx context.Context,
	scoringPassID string,
	body ScoringPassSealParams,
	opts ...option.RequestOption,
) (res *ScoringPassSealResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&body.Namespace, precfg.Namespace)
	requestconfig.UseDefaultParam(&body.ScopeID, precfg.ScopeID)
	if body.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if body.ScopeID.Value == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	if scoringPassID == "" {
		err = errors.New("missing required scoring_pass_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/scoring-passes/%s/seal",
		body.Namespace,
		body.ScopeID,
		scoringPassID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type ScoringPassNewResponse struct {
	CreatedAt        time.Time              `json:"created_at"         api:"required" format:"date-time"`
	CreatedBy        string                 `json:"created_by"         api:"required"`
	CreatedCommitID  int64                  `json:"created_commit_id"  api:"required"`
	DatasetCommitID  int64                  `json:"dataset_commit_id"  api:"required"`
	DatasetID        string                 `json:"dataset_id"         api:"required" format:"uuid"`
	DatasetVersionID string                 `json:"dataset_version_id" api:"required" format:"uuid"`
	Executor         map[string]interface{} `json:"executor"           api:"required"`
	ItemCount        int64                  `json:"item_count"         api:"required"`
	// Namespace that assigned the scope reference.
	Namespace                 ScoringPassNewResponseNamespace `json:"namespace"                    api:"required"`
	RequiredContext           [][]string                      `json:"required_context"             api:"required"`
	ScopeRef                  string                          `json:"scope_ref"                    api:"required"`
	ScorerID                  string                          `json:"scorer_id"                    api:"required" format:"uuid"`
	ScorerVersionID           string                          `json:"scorer_version_id"            api:"required" format:"uuid"`
	ScoringPassID             string                          `json:"scoring_pass_id"              api:"required" format:"uuid"`
	SourceEvaluationVersionID string                          `json:"source_evaluation_version_id" api:"required" format:"uuid"`
	SourceScoreCommitID       int64                           `json:"source_score_commit_id"       api:"required"`
	Status                    ScoringPassNewResponseStatus    `json:"status"                       api:"required"`
	ValueType                 ScoringPassNewResponseValueType `json:"value_type"                   api:"required"`
	ClosedAt                  time.Time                       `json:"closed_at"                                   format:"date-time"`
	ClosedCommitID            int64                           `json:"closed_commit_id"`
	SealedCommitID            int64                           `json:"sealed_commit_id"`
	JSON                      scoringPassNewResponseJSON      `json:"-"`
}

// scoringPassNewResponseJSON contains the JSON metadata for the struct
// [ScoringPassNewResponse]
type scoringPassNewResponseJSON struct {
	CreatedAt                 apijson.Field
	CreatedBy                 apijson.Field
	CreatedCommitID           apijson.Field
	DatasetCommitID           apijson.Field
	DatasetID                 apijson.Field
	DatasetVersionID          apijson.Field
	Executor                  apijson.Field
	ItemCount                 apijson.Field
	Namespace                 apijson.Field
	RequiredContext           apijson.Field
	ScopeRef                  apijson.Field
	ScorerID                  apijson.Field
	ScorerVersionID           apijson.Field
	ScoringPassID             apijson.Field
	SourceEvaluationVersionID apijson.Field
	SourceScoreCommitID       apijson.Field
	Status                    apijson.Field
	ValueType                 apijson.Field
	ClosedAt                  apijson.Field
	ClosedCommitID            apijson.Field
	SealedCommitID            apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ScoringPassNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassNewResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type ScoringPassNewResponseNamespace string

const (
	ScoringPassNewResponseNamespaceWandb ScoringPassNewResponseNamespace = "wandb"
)

func (r ScoringPassNewResponseNamespace) IsKnown() bool {
	switch r {
	case ScoringPassNewResponseNamespaceWandb:
		return true
	}
	return false
}

type ScoringPassNewResponseStatus string

const (
	ScoringPassNewResponseStatusOpen     ScoringPassNewResponseStatus = "open"
	ScoringPassNewResponseStatusSealed   ScoringPassNewResponseStatus = "sealed"
	ScoringPassNewResponseStatusCanceled ScoringPassNewResponseStatus = "canceled"
)

func (r ScoringPassNewResponseStatus) IsKnown() bool {
	switch r {
	case ScoringPassNewResponseStatusOpen, ScoringPassNewResponseStatusSealed, ScoringPassNewResponseStatusCanceled:
		return true
	}
	return false
}

type ScoringPassNewResponseValueType string

const (
	ScoringPassNewResponseValueTypeNull    ScoringPassNewResponseValueType = "null"
	ScoringPassNewResponseValueTypeBoolean ScoringPassNewResponseValueType = "boolean"
	ScoringPassNewResponseValueTypeInteger ScoringPassNewResponseValueType = "integer"
	ScoringPassNewResponseValueTypeNumber  ScoringPassNewResponseValueType = "number"
	ScoringPassNewResponseValueTypeString  ScoringPassNewResponseValueType = "string"
	ScoringPassNewResponseValueTypeJson    ScoringPassNewResponseValueType = "json"
)

func (r ScoringPassNewResponseValueType) IsKnown() bool {
	switch r {
	case ScoringPassNewResponseValueTypeNull,
		ScoringPassNewResponseValueTypeBoolean,
		ScoringPassNewResponseValueTypeInteger,
		ScoringPassNewResponseValueTypeNumber,
		ScoringPassNewResponseValueTypeString,
		ScoringPassNewResponseValueTypeJson:
		return true
	}
	return false
}

type ScoringPassListResponse struct {
	Results    []ScoringPassListResponseResult `json:"results"     api:"required"`
	NextCursor string                          `json:"next_cursor"`
	JSON       scoringPassListResponseJSON     `json:"-"`
}

// scoringPassListResponseJSON contains the JSON metadata for the struct
// [ScoringPassListResponse]
type scoringPassListResponseJSON struct {
	Results     apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassListResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassListResponseResult struct {
	CreatedAt        time.Time              `json:"created_at"         api:"required" format:"date-time"`
	CreatedBy        string                 `json:"created_by"         api:"required"`
	CreatedCommitID  int64                  `json:"created_commit_id"  api:"required"`
	DatasetCommitID  int64                  `json:"dataset_commit_id"  api:"required"`
	DatasetID        string                 `json:"dataset_id"         api:"required" format:"uuid"`
	DatasetVersionID string                 `json:"dataset_version_id" api:"required" format:"uuid"`
	Executor         map[string]interface{} `json:"executor"           api:"required"`
	ItemCount        int64                  `json:"item_count"         api:"required"`
	// Namespace that assigned the scope reference.
	Namespace                 ScoringPassListResponseResultsNamespace `json:"namespace"                    api:"required"`
	Progress                  ScoringPassListResponseResultsProgress  `json:"progress"                     api:"required"`
	RequiredContext           [][]string                              `json:"required_context"             api:"required"`
	ScopeRef                  string                                  `json:"scope_ref"                    api:"required"`
	ScorerID                  string                                  `json:"scorer_id"                    api:"required" format:"uuid"`
	ScorerVersionID           string                                  `json:"scorer_version_id"            api:"required" format:"uuid"`
	ScoringPassID             string                                  `json:"scoring_pass_id"              api:"required" format:"uuid"`
	SourceEvaluationVersionID string                                  `json:"source_evaluation_version_id" api:"required" format:"uuid"`
	SourceScoreCommitID       int64                                   `json:"source_score_commit_id"       api:"required"`
	Status                    ScoringPassListResponseResultsStatus    `json:"status"                       api:"required"`
	ValueType                 ScoringPassListResponseResultsValueType `json:"value_type"                   api:"required"`
	ClosedAt                  time.Time                               `json:"closed_at"                                   format:"date-time"`
	ClosedCommitID            int64                                   `json:"closed_commit_id"`
	SealedCommitID            int64                                   `json:"sealed_commit_id"`
	JSON                      scoringPassListResponseResultJSON       `json:"-"`
}

// scoringPassListResponseResultJSON contains the JSON metadata for the struct
// [ScoringPassListResponseResult]
type scoringPassListResponseResultJSON struct {
	CreatedAt                 apijson.Field
	CreatedBy                 apijson.Field
	CreatedCommitID           apijson.Field
	DatasetCommitID           apijson.Field
	DatasetID                 apijson.Field
	DatasetVersionID          apijson.Field
	Executor                  apijson.Field
	ItemCount                 apijson.Field
	Namespace                 apijson.Field
	Progress                  apijson.Field
	RequiredContext           apijson.Field
	ScopeRef                  apijson.Field
	ScorerID                  apijson.Field
	ScorerVersionID           apijson.Field
	ScoringPassID             apijson.Field
	SourceEvaluationVersionID apijson.Field
	SourceScoreCommitID       apijson.Field
	Status                    apijson.Field
	ValueType                 apijson.Field
	ClosedAt                  apijson.Field
	ClosedCommitID            apijson.Field
	SealedCommitID            apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ScoringPassListResponseResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassListResponseResultJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type ScoringPassListResponseResultsNamespace string

const (
	ScoringPassListResponseResultsNamespaceWandb ScoringPassListResponseResultsNamespace = "wandb"
)

func (r ScoringPassListResponseResultsNamespace) IsKnown() bool {
	switch r {
	case ScoringPassListResponseResultsNamespaceWandb:
		return true
	}
	return false
}

type ScoringPassListResponseResultsProgress struct {
	Errored    int64                                      `json:"errored"    api:"required"`
	Pending    int64                                      `json:"pending"    api:"required"`
	Publishing int64                                      `json:"publishing" api:"required"`
	Scored     int64                                      `json:"scored"     api:"required"`
	Skipped    int64                                      `json:"skipped"    api:"required"`
	JSON       scoringPassListResponseResultsProgressJSON `json:"-"`
}

// scoringPassListResponseResultsProgressJSON contains the JSON metadata for the
// struct [ScoringPassListResponseResultsProgress]
type scoringPassListResponseResultsProgressJSON struct {
	Errored     apijson.Field
	Pending     apijson.Field
	Publishing  apijson.Field
	Scored      apijson.Field
	Skipped     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassListResponseResultsProgress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassListResponseResultsProgressJSON) RawJSON() string {
	return r.raw
}

type ScoringPassListResponseResultsStatus string

const (
	ScoringPassListResponseResultsStatusOpen     ScoringPassListResponseResultsStatus = "open"
	ScoringPassListResponseResultsStatusSealed   ScoringPassListResponseResultsStatus = "sealed"
	ScoringPassListResponseResultsStatusCanceled ScoringPassListResponseResultsStatus = "canceled"
)

func (r ScoringPassListResponseResultsStatus) IsKnown() bool {
	switch r {
	case ScoringPassListResponseResultsStatusOpen,
		ScoringPassListResponseResultsStatusSealed,
		ScoringPassListResponseResultsStatusCanceled:
		return true
	}
	return false
}

type ScoringPassListResponseResultsValueType string

const (
	ScoringPassListResponseResultsValueTypeNull    ScoringPassListResponseResultsValueType = "null"
	ScoringPassListResponseResultsValueTypeBoolean ScoringPassListResponseResultsValueType = "boolean"
	ScoringPassListResponseResultsValueTypeInteger ScoringPassListResponseResultsValueType = "integer"
	ScoringPassListResponseResultsValueTypeNumber  ScoringPassListResponseResultsValueType = "number"
	ScoringPassListResponseResultsValueTypeString  ScoringPassListResponseResultsValueType = "string"
	ScoringPassListResponseResultsValueTypeJson    ScoringPassListResponseResultsValueType = "json"
)

func (r ScoringPassListResponseResultsValueType) IsKnown() bool {
	switch r {
	case ScoringPassListResponseResultsValueTypeNull,
		ScoringPassListResponseResultsValueTypeBoolean,
		ScoringPassListResponseResultsValueTypeInteger,
		ScoringPassListResponseResultsValueTypeNumber,
		ScoringPassListResponseResultsValueTypeString,
		ScoringPassListResponseResultsValueTypeJson:
		return true
	}
	return false
}

type ScoringPassCancelResponse struct {
	CommitID      int64                         `json:"commit_id"       api:"required"`
	ScoringPassID string                        `json:"scoring_pass_id" api:"required" format:"uuid"`
	JSON          scoringPassCancelResponseJSON `json:"-"`
}

// scoringPassCancelResponseJSON contains the JSON metadata for the struct
// [ScoringPassCancelResponse]
type scoringPassCancelResponseJSON struct {
	CommitID      apijson.Field
	ScoringPassID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ScoringPassCancelResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCancelResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponse struct {
	Left       ScoringPassCompareResponseLeft  `json:"left"        api:"required"`
	Right      ScoringPassCompareResponseRight `json:"right"       api:"required"`
	Rows       []ScoringPassCompareResponseRow `json:"rows"        api:"required"`
	NextCursor string                          `json:"next_cursor"`
	JSON       scoringPassCompareResponseJSON  `json:"-"`
}

// scoringPassCompareResponseJSON contains the JSON metadata for the struct
// [ScoringPassCompareResponse]
type scoringPassCompareResponseJSON struct {
	Left        apijson.Field
	Right       apijson.Field
	Rows        apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseLeft struct {
	ContributingCount int64                                   `json:"contributing_count" api:"required"`
	Counts            ScoringPassCompareResponseLeftCounts    `json:"counts"             api:"required"`
	CutoffCommitID    int64                                   `json:"cutoff_commit_id"   api:"required"`
	Mean              float64                                 `json:"mean"               api:"required,nullable"`
	ScorerID          string                                  `json:"scorer_id"          api:"required"          format:"uuid"`
	ScorerVersionID   string                                  `json:"scorer_version_id"  api:"required"          format:"uuid"`
	ScoringPassID     string                                  `json:"scoring_pass_id"    api:"required,nullable" format:"uuid"`
	TrueRate          float64                                 `json:"true_rate"          api:"required,nullable"`
	ValueType         ScoringPassCompareResponseLeftValueType `json:"value_type"         api:"required"`
	JSON              scoringPassCompareResponseLeftJSON      `json:"-"`
}

// scoringPassCompareResponseLeftJSON contains the JSON metadata for the struct
// [ScoringPassCompareResponseLeft]
type scoringPassCompareResponseLeftJSON struct {
	ContributingCount apijson.Field
	Counts            apijson.Field
	CutoffCommitID    apijson.Field
	Mean              apijson.Field
	ScorerID          apijson.Field
	ScorerVersionID   apijson.Field
	ScoringPassID     apijson.Field
	TrueRate          apijson.Field
	ValueType         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ScoringPassCompareResponseLeft) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseLeftJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseLeftCounts struct {
	Errored     int64                                    `json:"errored"      api:"required"`
	NoScore     int64                                    `json:"no_score"     api:"required"`
	NotSelected int64                                    `json:"not_selected" api:"required"`
	Scored      int64                                    `json:"scored"       api:"required"`
	Skipped     int64                                    `json:"skipped"      api:"required"`
	JSON        scoringPassCompareResponseLeftCountsJSON `json:"-"`
}

// scoringPassCompareResponseLeftCountsJSON contains the JSON metadata for the
// struct [ScoringPassCompareResponseLeftCounts]
type scoringPassCompareResponseLeftCountsJSON struct {
	Errored     apijson.Field
	NoScore     apijson.Field
	NotSelected apijson.Field
	Scored      apijson.Field
	Skipped     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponseLeftCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseLeftCountsJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseLeftValueType string

const (
	ScoringPassCompareResponseLeftValueTypeNull    ScoringPassCompareResponseLeftValueType = "null"
	ScoringPassCompareResponseLeftValueTypeBoolean ScoringPassCompareResponseLeftValueType = "boolean"
	ScoringPassCompareResponseLeftValueTypeInteger ScoringPassCompareResponseLeftValueType = "integer"
	ScoringPassCompareResponseLeftValueTypeNumber  ScoringPassCompareResponseLeftValueType = "number"
	ScoringPassCompareResponseLeftValueTypeString  ScoringPassCompareResponseLeftValueType = "string"
	ScoringPassCompareResponseLeftValueTypeJson    ScoringPassCompareResponseLeftValueType = "json"
)

func (r ScoringPassCompareResponseLeftValueType) IsKnown() bool {
	switch r {
	case ScoringPassCompareResponseLeftValueTypeNull,
		ScoringPassCompareResponseLeftValueTypeBoolean,
		ScoringPassCompareResponseLeftValueTypeInteger,
		ScoringPassCompareResponseLeftValueTypeNumber,
		ScoringPassCompareResponseLeftValueTypeString,
		ScoringPassCompareResponseLeftValueTypeJson:
		return true
	}
	return false
}

type ScoringPassCompareResponseRight struct {
	ContributingCount int64                                    `json:"contributing_count" api:"required"`
	Counts            ScoringPassCompareResponseRightCounts    `json:"counts"             api:"required"`
	CutoffCommitID    int64                                    `json:"cutoff_commit_id"   api:"required"`
	Mean              float64                                  `json:"mean"               api:"required,nullable"`
	ScorerID          string                                   `json:"scorer_id"          api:"required"          format:"uuid"`
	ScorerVersionID   string                                   `json:"scorer_version_id"  api:"required"          format:"uuid"`
	ScoringPassID     string                                   `json:"scoring_pass_id"    api:"required,nullable" format:"uuid"`
	TrueRate          float64                                  `json:"true_rate"          api:"required,nullable"`
	ValueType         ScoringPassCompareResponseRightValueType `json:"value_type"         api:"required"`
	JSON              scoringPassCompareResponseRightJSON      `json:"-"`
}

// scoringPassCompareResponseRightJSON contains the JSON metadata for the struct
// [ScoringPassCompareResponseRight]
type scoringPassCompareResponseRightJSON struct {
	ContributingCount apijson.Field
	Counts            apijson.Field
	CutoffCommitID    apijson.Field
	Mean              apijson.Field
	ScorerID          apijson.Field
	ScorerVersionID   apijson.Field
	ScoringPassID     apijson.Field
	TrueRate          apijson.Field
	ValueType         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ScoringPassCompareResponseRight) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseRightJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseRightCounts struct {
	Errored     int64                                     `json:"errored"      api:"required"`
	NoScore     int64                                     `json:"no_score"     api:"required"`
	NotSelected int64                                     `json:"not_selected" api:"required"`
	Scored      int64                                     `json:"scored"       api:"required"`
	Skipped     int64                                     `json:"skipped"      api:"required"`
	JSON        scoringPassCompareResponseRightCountsJSON `json:"-"`
}

// scoringPassCompareResponseRightCountsJSON contains the JSON metadata for the
// struct [ScoringPassCompareResponseRightCounts]
type scoringPassCompareResponseRightCountsJSON struct {
	Errored     apijson.Field
	NoScore     apijson.Field
	NotSelected apijson.Field
	Scored      apijson.Field
	Skipped     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponseRightCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseRightCountsJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseRightValueType string

const (
	ScoringPassCompareResponseRightValueTypeNull    ScoringPassCompareResponseRightValueType = "null"
	ScoringPassCompareResponseRightValueTypeBoolean ScoringPassCompareResponseRightValueType = "boolean"
	ScoringPassCompareResponseRightValueTypeInteger ScoringPassCompareResponseRightValueType = "integer"
	ScoringPassCompareResponseRightValueTypeNumber  ScoringPassCompareResponseRightValueType = "number"
	ScoringPassCompareResponseRightValueTypeString  ScoringPassCompareResponseRightValueType = "string"
	ScoringPassCompareResponseRightValueTypeJson    ScoringPassCompareResponseRightValueType = "json"
)

func (r ScoringPassCompareResponseRightValueType) IsKnown() bool {
	switch r {
	case ScoringPassCompareResponseRightValueTypeNull,
		ScoringPassCompareResponseRightValueTypeBoolean,
		ScoringPassCompareResponseRightValueTypeInteger,
		ScoringPassCompareResponseRightValueTypeNumber,
		ScoringPassCompareResponseRightValueTypeString,
		ScoringPassCompareResponseRightValueTypeJson:
		return true
	}
	return false
}

type ScoringPassCompareResponseRow struct {
	CaseID string                              `json:"case_id" api:"required" format:"uuid"`
	Left   ScoringPassCompareResponseRowsLeft  `json:"left"    api:"required"`
	Right  ScoringPassCompareResponseRowsRight `json:"right"   api:"required"`
	JSON   scoringPassCompareResponseRowJSON   `json:"-"`
}

// scoringPassCompareResponseRowJSON contains the JSON metadata for the struct
// [ScoringPassCompareResponseRow]
type scoringPassCompareResponseRowJSON struct {
	CaseID      apijson.Field
	Left        apijson.Field
	Right       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponseRow) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseRowJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseRowsLeft struct {
	Status  ScoringPassCompareResponseRowsLeftStatus `json:"status"   api:"required"`
	ScoreID string                                   `json:"score_id"                format:"uuid"`
	Value   interface{}                              `json:"value"`
	JSON    scoringPassCompareResponseRowsLeftJSON   `json:"-"`
}

// scoringPassCompareResponseRowsLeftJSON contains the JSON metadata for the struct
// [ScoringPassCompareResponseRowsLeft]
type scoringPassCompareResponseRowsLeftJSON struct {
	Status      apijson.Field
	ScoreID     apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponseRowsLeft) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseRowsLeftJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseRowsLeftStatus string

const (
	ScoringPassCompareResponseRowsLeftStatusScored      ScoringPassCompareResponseRowsLeftStatus = "scored"
	ScoringPassCompareResponseRowsLeftStatusSkipped     ScoringPassCompareResponseRowsLeftStatus = "skipped"
	ScoringPassCompareResponseRowsLeftStatusErrored     ScoringPassCompareResponseRowsLeftStatus = "errored"
	ScoringPassCompareResponseRowsLeftStatusNotSelected ScoringPassCompareResponseRowsLeftStatus = "not_selected"
	ScoringPassCompareResponseRowsLeftStatusNoScore     ScoringPassCompareResponseRowsLeftStatus = "no_score"
)

func (r ScoringPassCompareResponseRowsLeftStatus) IsKnown() bool {
	switch r {
	case ScoringPassCompareResponseRowsLeftStatusScored,
		ScoringPassCompareResponseRowsLeftStatusSkipped,
		ScoringPassCompareResponseRowsLeftStatusErrored,
		ScoringPassCompareResponseRowsLeftStatusNotSelected,
		ScoringPassCompareResponseRowsLeftStatusNoScore:
		return true
	}
	return false
}

type ScoringPassCompareResponseRowsRight struct {
	Status  ScoringPassCompareResponseRowsRightStatus `json:"status"   api:"required"`
	ScoreID string                                    `json:"score_id"                format:"uuid"`
	Value   interface{}                               `json:"value"`
	JSON    scoringPassCompareResponseRowsRightJSON   `json:"-"`
}

// scoringPassCompareResponseRowsRightJSON contains the JSON metadata for the
// struct [ScoringPassCompareResponseRowsRight]
type scoringPassCompareResponseRowsRightJSON struct {
	Status      apijson.Field
	ScoreID     apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassCompareResponseRowsRight) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassCompareResponseRowsRightJSON) RawJSON() string {
	return r.raw
}

type ScoringPassCompareResponseRowsRightStatus string

const (
	ScoringPassCompareResponseRowsRightStatusScored      ScoringPassCompareResponseRowsRightStatus = "scored"
	ScoringPassCompareResponseRowsRightStatusSkipped     ScoringPassCompareResponseRowsRightStatus = "skipped"
	ScoringPassCompareResponseRowsRightStatusErrored     ScoringPassCompareResponseRowsRightStatus = "errored"
	ScoringPassCompareResponseRowsRightStatusNotSelected ScoringPassCompareResponseRowsRightStatus = "not_selected"
	ScoringPassCompareResponseRowsRightStatusNoScore     ScoringPassCompareResponseRowsRightStatus = "no_score"
)

func (r ScoringPassCompareResponseRowsRightStatus) IsKnown() bool {
	switch r {
	case ScoringPassCompareResponseRowsRightStatusScored,
		ScoringPassCompareResponseRowsRightStatusSkipped,
		ScoringPassCompareResponseRowsRightStatusErrored,
		ScoringPassCompareResponseRowsRightStatusNotSelected,
		ScoringPassCompareResponseRowsRightStatusNoScore:
		return true
	}
	return false
}

type ScoringPassGetResponse struct {
	CreatedAt        time.Time              `json:"created_at"         api:"required" format:"date-time"`
	CreatedBy        string                 `json:"created_by"         api:"required"`
	CreatedCommitID  int64                  `json:"created_commit_id"  api:"required"`
	DatasetCommitID  int64                  `json:"dataset_commit_id"  api:"required"`
	DatasetID        string                 `json:"dataset_id"         api:"required" format:"uuid"`
	DatasetVersionID string                 `json:"dataset_version_id" api:"required" format:"uuid"`
	Executor         map[string]interface{} `json:"executor"           api:"required"`
	ItemCount        int64                  `json:"item_count"         api:"required"`
	// Namespace that assigned the scope reference.
	Namespace                 ScoringPassGetResponseNamespace `json:"namespace"                    api:"required"`
	Progress                  ScoringPassGetResponseProgress  `json:"progress"                     api:"required"`
	RequiredContext           [][]string                      `json:"required_context"             api:"required"`
	ScopeRef                  string                          `json:"scope_ref"                    api:"required"`
	ScorerID                  string                          `json:"scorer_id"                    api:"required" format:"uuid"`
	ScorerVersionID           string                          `json:"scorer_version_id"            api:"required" format:"uuid"`
	ScoringPassID             string                          `json:"scoring_pass_id"              api:"required" format:"uuid"`
	SourceEvaluationVersionID string                          `json:"source_evaluation_version_id" api:"required" format:"uuid"`
	SourceScoreCommitID       int64                           `json:"source_score_commit_id"       api:"required"`
	Status                    ScoringPassGetResponseStatus    `json:"status"                       api:"required"`
	ValueType                 ScoringPassGetResponseValueType `json:"value_type"                   api:"required"`
	ClosedAt                  time.Time                       `json:"closed_at"                                   format:"date-time"`
	ClosedCommitID            int64                           `json:"closed_commit_id"`
	SealedCommitID            int64                           `json:"sealed_commit_id"`
	JSON                      scoringPassGetResponseJSON      `json:"-"`
}

// scoringPassGetResponseJSON contains the JSON metadata for the struct
// [ScoringPassGetResponse]
type scoringPassGetResponseJSON struct {
	CreatedAt                 apijson.Field
	CreatedBy                 apijson.Field
	CreatedCommitID           apijson.Field
	DatasetCommitID           apijson.Field
	DatasetID                 apijson.Field
	DatasetVersionID          apijson.Field
	Executor                  apijson.Field
	ItemCount                 apijson.Field
	Namespace                 apijson.Field
	Progress                  apijson.Field
	RequiredContext           apijson.Field
	ScopeRef                  apijson.Field
	ScorerID                  apijson.Field
	ScorerVersionID           apijson.Field
	ScoringPassID             apijson.Field
	SourceEvaluationVersionID apijson.Field
	SourceScoreCommitID       apijson.Field
	Status                    apijson.Field
	ValueType                 apijson.Field
	ClosedAt                  apijson.Field
	ClosedCommitID            apijson.Field
	SealedCommitID            apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ScoringPassGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassGetResponseJSON) RawJSON() string {
	return r.raw
}

// Namespace that assigned the scope reference.
type ScoringPassGetResponseNamespace string

const (
	ScoringPassGetResponseNamespaceWandb ScoringPassGetResponseNamespace = "wandb"
)

func (r ScoringPassGetResponseNamespace) IsKnown() bool {
	switch r {
	case ScoringPassGetResponseNamespaceWandb:
		return true
	}
	return false
}

type ScoringPassGetResponseProgress struct {
	Errored    int64                              `json:"errored"    api:"required"`
	Pending    int64                              `json:"pending"    api:"required"`
	Publishing int64                              `json:"publishing" api:"required"`
	Scored     int64                              `json:"scored"     api:"required"`
	Skipped    int64                              `json:"skipped"    api:"required"`
	JSON       scoringPassGetResponseProgressJSON `json:"-"`
}

// scoringPassGetResponseProgressJSON contains the JSON metadata for the struct
// [ScoringPassGetResponseProgress]
type scoringPassGetResponseProgressJSON struct {
	Errored     apijson.Field
	Pending     apijson.Field
	Publishing  apijson.Field
	Scored      apijson.Field
	Skipped     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassGetResponseProgress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassGetResponseProgressJSON) RawJSON() string {
	return r.raw
}

type ScoringPassGetResponseStatus string

const (
	ScoringPassGetResponseStatusOpen     ScoringPassGetResponseStatus = "open"
	ScoringPassGetResponseStatusSealed   ScoringPassGetResponseStatus = "sealed"
	ScoringPassGetResponseStatusCanceled ScoringPassGetResponseStatus = "canceled"
)

func (r ScoringPassGetResponseStatus) IsKnown() bool {
	switch r {
	case ScoringPassGetResponseStatusOpen, ScoringPassGetResponseStatusSealed, ScoringPassGetResponseStatusCanceled:
		return true
	}
	return false
}

type ScoringPassGetResponseValueType string

const (
	ScoringPassGetResponseValueTypeNull    ScoringPassGetResponseValueType = "null"
	ScoringPassGetResponseValueTypeBoolean ScoringPassGetResponseValueType = "boolean"
	ScoringPassGetResponseValueTypeInteger ScoringPassGetResponseValueType = "integer"
	ScoringPassGetResponseValueTypeNumber  ScoringPassGetResponseValueType = "number"
	ScoringPassGetResponseValueTypeString  ScoringPassGetResponseValueType = "string"
	ScoringPassGetResponseValueTypeJson    ScoringPassGetResponseValueType = "json"
)

func (r ScoringPassGetResponseValueType) IsKnown() bool {
	switch r {
	case ScoringPassGetResponseValueTypeNull,
		ScoringPassGetResponseValueTypeBoolean,
		ScoringPassGetResponseValueTypeInteger,
		ScoringPassGetResponseValueTypeNumber,
		ScoringPassGetResponseValueTypeString,
		ScoringPassGetResponseValueTypeJson:
		return true
	}
	return false
}

type ScoringPassListItemsResponse struct {
	Results    []ScoringPassListItemsResponseResult `json:"results"     api:"required"`
	NextCursor string                               `json:"next_cursor"`
	JSON       scoringPassListItemsResponseJSON     `json:"-"`
}

// scoringPassListItemsResponseJSON contains the JSON metadata for the struct
// [ScoringPassListItemsResponse]
type scoringPassListItemsResponseJSON struct {
	Results     apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassListItemsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassListItemsResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassListItemsResponseResult struct {
	Attributes      map[string]interface{}                          `json:"attributes"       api:"required"`
	CaseID          string                                          `json:"case_id"          api:"required" format:"uuid"`
	ContextState    ScoringPassListItemsResponseResultsContextState `json:"context_state"    api:"required"`
	MissingPaths    [][]string                                      `json:"missing_paths"    api:"required"`
	Ordinal         int64                                           `json:"ordinal"          api:"required"`
	State           ScoringPassListItemsResponseResultsState        `json:"state"            api:"required"`
	UnknownPaths    [][]string                                      `json:"unknown_paths"    api:"required"`
	CommitID        int64                                           `json:"commit_id"`
	Input           interface{}                                     `json:"input"`
	Output          interface{}                                     `json:"output"`
	ReasonCode      string                                          `json:"reason_code"`
	ReasonDetail    string                                          `json:"reason_detail"`
	ReportedBy      string                                          `json:"reported_by"`
	ScoreAttributes map[string]interface{}                          `json:"score_attributes"`
	ScoreID         string                                          `json:"score_id"                        format:"uuid"`
	ScoreValue      interface{}                                     `json:"score_value"`
	JSON            scoringPassListItemsResponseResultJSON          `json:"-"`
}

// scoringPassListItemsResponseResultJSON contains the JSON metadata for the struct
// [ScoringPassListItemsResponseResult]
type scoringPassListItemsResponseResultJSON struct {
	Attributes      apijson.Field
	CaseID          apijson.Field
	ContextState    apijson.Field
	MissingPaths    apijson.Field
	Ordinal         apijson.Field
	State           apijson.Field
	UnknownPaths    apijson.Field
	CommitID        apijson.Field
	Input           apijson.Field
	Output          apijson.Field
	ReasonCode      apijson.Field
	ReasonDetail    apijson.Field
	ReportedBy      apijson.Field
	ScoreAttributes apijson.Field
	ScoreID         apijson.Field
	ScoreValue      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *ScoringPassListItemsResponseResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassListItemsResponseResultJSON) RawJSON() string {
	return r.raw
}

type ScoringPassListItemsResponseResultsContextState string

const (
	ScoringPassListItemsResponseResultsContextStateAvailable       ScoringPassListItemsResponseResultsContextState = "available"
	ScoringPassListItemsResponseResultsContextStateUnavailable     ScoringPassListItemsResponseResultsContextState = "unavailable"
	ScoringPassListItemsResponseResultsContextStatePresenceUnknown ScoringPassListItemsResponseResultsContextState = "presence_unknown"
)

func (r ScoringPassListItemsResponseResultsContextState) IsKnown() bool {
	switch r {
	case ScoringPassListItemsResponseResultsContextStateAvailable,
		ScoringPassListItemsResponseResultsContextStateUnavailable,
		ScoringPassListItemsResponseResultsContextStatePresenceUnknown:
		return true
	}
	return false
}

type ScoringPassListItemsResponseResultsState string

const (
	ScoringPassListItemsResponseResultsStatePending    ScoringPassListItemsResponseResultsState = "pending"
	ScoringPassListItemsResponseResultsStatePublishing ScoringPassListItemsResponseResultsState = "publishing"
	ScoringPassListItemsResponseResultsStateScored     ScoringPassListItemsResponseResultsState = "scored"
	ScoringPassListItemsResponseResultsStateSkipped    ScoringPassListItemsResponseResultsState = "skipped"
	ScoringPassListItemsResponseResultsStateErrored    ScoringPassListItemsResponseResultsState = "errored"
)

func (r ScoringPassListItemsResponseResultsState) IsKnown() bool {
	switch r {
	case ScoringPassListItemsResponseResultsStatePending,
		ScoringPassListItemsResponseResultsStatePublishing,
		ScoringPassListItemsResponseResultsStateScored,
		ScoringPassListItemsResponseResultsStateSkipped,
		ScoringPassListItemsResponseResultsStateErrored:
		return true
	}
	return false
}

type ScoringPassRecordResultsResponse struct {
	CommitID int64 `json:"commit_id" api:"required"`
	// Scores recorded by this write, one entry per scored outcome in Case ID order.
	Scores        []ScoringPassRecordResultsResponseScore `json:"scores"          api:"required"`
	ScoringPassID string                                  `json:"scoring_pass_id" api:"required" format:"uuid"`
	JSON          scoringPassRecordResultsResponseJSON    `json:"-"`
}

// scoringPassRecordResultsResponseJSON contains the JSON metadata for the struct
// [ScoringPassRecordResultsResponse]
type scoringPassRecordResultsResponseJSON struct {
	CommitID      apijson.Field
	Scores        apijson.Field
	ScoringPassID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ScoringPassRecordResultsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassRecordResultsResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassRecordResultsResponseScore struct {
	CaseID  string                                    `json:"case_id"  api:"required" format:"uuid"`
	ScoreID string                                    `json:"score_id" api:"required" format:"uuid"`
	JSON    scoringPassRecordResultsResponseScoreJSON `json:"-"`
}

// scoringPassRecordResultsResponseScoreJSON contains the JSON metadata for the
// struct [ScoringPassRecordResultsResponseScore]
type scoringPassRecordResultsResponseScoreJSON struct {
	CaseID      apijson.Field
	ScoreID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScoringPassRecordResultsResponseScore) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassRecordResultsResponseScoreJSON) RawJSON() string {
	return r.raw
}

type ScoringPassSealResponse struct {
	CommitID      int64                       `json:"commit_id"       api:"required"`
	ScoringPassID string                      `json:"scoring_pass_id" api:"required" format:"uuid"`
	JSON          scoringPassSealResponseJSON `json:"-"`
}

// scoringPassSealResponseJSON contains the JSON metadata for the struct
// [ScoringPassSealResponse]
type scoringPassSealResponseJSON struct {
	CommitID      apijson.Field
	ScoringPassID apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ScoringPassSealResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scoringPassSealResponseJSON) RawJSON() string {
	return r.raw
}

type ScoringPassNewParams struct {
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
	// Explicit Case membership at the source Dataset version. Each ID must be unique.
	CaseIDs         param.Field[[]string] `json:"case_ids"          api:"required" format:"uuid"`
	ScorerID        param.Field[string]   `json:"scorer_id"         api:"required" format:"uuid"`
	ScorerVersionID param.Field[string]   `json:"scorer_version_id" api:"required" format:"uuid"`
	// Caller-supplied, non-secret execution provenance. CES does not execute it. At
	// most 4096 bytes as canonical JSON.
	Executor param.Field[map[string]interface{}] `json:"executor"`
	// Each path starts with input, output, or attributes, followed by literal object
	// keys. At most 16 segments per path.
	RequiredContext param.Field[[][]string] `json:"required_context"`
}

func (r ScoringPassNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ScoringPassListParams struct {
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
	// The previous response's next_cursor value. Omit for the first page.
	Cursor param.Field[string] `query:"cursor"`
	// Maximum number of results to return in one page.
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [ScoringPassListParams]'s query parameters as `url.Values`.
func (r ScoringPassListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ScoringPassCancelParams struct {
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

type ScoringPassCompareParams struct {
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
	// A scoring_pass_id, or a scorer_version_id selected on this Evaluation version.
	Left param.Field[ScoringPassCompareParamsLeft] `json:"left" api:"required"`
	// A scoring_pass_id, or a scorer_version_id selected on this Evaluation version.
	Right param.Field[ScoringPassCompareParamsRight] `json:"right" api:"required"`
	// The previous response's next_cursor value. Omit for the first page.
	Cursor param.Field[string] `json:"cursor"`
	// Maximum number of results to return in one page.
	Limit param.Field[int64] `json:"limit"`
}

func (r ScoringPassCompareParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A scoring_pass_id, or a scorer_version_id selected on this Evaluation version.
type ScoringPassCompareParamsLeft struct {
	ScorerVersionID param.Field[string] `json:"scorer_version_id" format:"uuid"`
	ScoringPassID   param.Field[string] `json:"scoring_pass_id"   format:"uuid"`
}

func (r ScoringPassCompareParamsLeft) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A scoring_pass_id, or a scorer_version_id selected on this Evaluation version.
type ScoringPassCompareParamsRight struct {
	ScorerVersionID param.Field[string] `json:"scorer_version_id" format:"uuid"`
	ScoringPassID   param.Field[string] `json:"scoring_pass_id"   format:"uuid"`
}

func (r ScoringPassCompareParamsRight) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ScoringPassGetParams struct {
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

type ScoringPassListItemsParams struct {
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
	// The previous response's next_cursor value. Omit for the first page.
	Cursor param.Field[string] `query:"cursor"`
	// Maximum number of results to return in one page.
	Limit param.Field[int64] `query:"limit"`
	// Restrict the page to this item state.
	State param.Field[ScoringPassListItemsParamsState] `query:"state"`
}

// URLQuery serializes [ScoringPassListItemsParams]'s query parameters as
// `url.Values`.
func (r ScoringPassListItemsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Restrict the page to this item state.
type ScoringPassListItemsParamsState string

const (
	ScoringPassListItemsParamsStatePending    ScoringPassListItemsParamsState = "pending"
	ScoringPassListItemsParamsStatePublishing ScoringPassListItemsParamsState = "publishing"
	ScoringPassListItemsParamsStateScored     ScoringPassListItemsParamsState = "scored"
	ScoringPassListItemsParamsStateSkipped    ScoringPassListItemsParamsState = "skipped"
	ScoringPassListItemsParamsStateErrored    ScoringPassListItemsParamsState = "errored"
)

func (r ScoringPassListItemsParamsState) IsKnown() bool {
	switch r {
	case ScoringPassListItemsParamsStatePending,
		ScoringPassListItemsParamsStatePublishing,
		ScoringPassListItemsParamsStateScored,
		ScoringPassListItemsParamsStateSkipped,
		ScoringPassListItemsParamsStateErrored:
		return true
	}
	return false
}

type ScoringPassRecordResultsParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID  param.Field[string]                                  `path:"scope_id" api:"required"`
	Outcomes param.Field[[]ScoringPassRecordResultsParamsOutcome] `                api:"required" json:"outcomes"`
}

func (r ScoringPassRecordResultsParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ScoringPassRecordResultsParamsOutcome struct {
	CaseID     param.Field[string]                                      `json:"case_id"     api:"required" format:"uuid"`
	State      param.Field[ScoringPassRecordResultsParamsOutcomesState] `json:"state"       api:"required"`
	Attributes param.Field[map[string]interface{}]                      `json:"attributes"`
	ReasonCode param.Field[string]                                      `json:"reason_code"`
	// Non-secret detail about the skip or error.
	ReasonDetail param.Field[string] `json:"reason_detail"`
	// Required for scored outcomes. The Scorer version's value type is enforced.
	Value param.Field[interface{}] `json:"value"`
}

func (r ScoringPassRecordResultsParamsOutcome) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ScoringPassRecordResultsParamsOutcomesState string

const (
	ScoringPassRecordResultsParamsOutcomesStateScored  ScoringPassRecordResultsParamsOutcomesState = "scored"
	ScoringPassRecordResultsParamsOutcomesStateSkipped ScoringPassRecordResultsParamsOutcomesState = "skipped"
	ScoringPassRecordResultsParamsOutcomesStateErrored ScoringPassRecordResultsParamsOutcomesState = "errored"
)

func (r ScoringPassRecordResultsParamsOutcomesState) IsKnown() bool {
	switch r {
	case ScoringPassRecordResultsParamsOutcomesStateScored,
		ScoringPassRecordResultsParamsOutcomesStateSkipped,
		ScoringPassRecordResultsParamsOutcomesStateErrored:
		return true
	}
	return false
}

type ScoringPassSealParams struct {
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
