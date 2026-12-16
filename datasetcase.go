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

// DatasetCaseService contains methods and other services that help with
// interacting with the CoreWeave Evaluations API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDatasetCaseService] method instead.
type DatasetCaseService struct {
	Options []option.RequestOption
	Tags    *DatasetCaseTagService
}

// NewDatasetCaseService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDatasetCaseService(opts ...option.RequestOption) (r *DatasetCaseService) {
	r = &DatasetCaseService{}
	r.Options = opts
	r.Tags = NewDatasetCaseTagService(opts...)
	return
}

// Stores a batch of cases. Each case contains an input, an output, and optional
// metadata, such as the model or checkpoint that produced the output.
//
// Top-level fields in input and output objects are added to the dataset's field
// catalog. The response returns case IDs in request order.
//
// A request that sets `production_trace` returns 501 `not_implemented` with
// `Cache-Control: no-store` before reserving a write if the production-trace
// column is not installed. A completed request with the same `Idempotency-Key`
// still returns its receipt.
//
// Request bodies must be at most 16 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *DatasetCaseService) Add(
	ctx context.Context,
	datasetID string,
	params DatasetCaseAddParams,
	opts ...option.RequestOption,
) (res *DatasetCaseAddResponse, err error) {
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
	if datasetID == "" {
		err = errors.New("missing required dataset_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/scopes/%s/datasets/%s/cases", params.Namespace, params.ScopeID, datasetID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// In the current pending version, replace a case with a new case that keeps its
// example key, variant, attributes, trace and tags. If no example key exists, the
// original case ID becomes the key. Previous versions, scores and trajectory turns
// keep the original case. When the source version belongs to a different dataset
// in the same scope, add the original case to the destination without changing its
// ID or content. A duplicate promotion returns 409. Revisions require case removal
// to be enabled. A retry with the same Idempotency-Key replays the first result.
//
// Request bodies must be at most 1 MiB. Bodies larger than the limit are rejected
// with 413 Request Entity Too Large.
func (r *DatasetCaseService) Revise(
	ctx context.Context,
	datasetID string,
	params DatasetCaseReviseParams,
	opts ...option.RequestOption,
) (res *DatasetCaseReviseResponse, err error) {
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
	if datasetID == "" {
		err = errors.New("missing required dataset_id parameter")
		return nil, err
	}
	path := fmt.Sprintf(
		"v1/namespaces/%s/scopes/%s/datasets/%s/cases/revise",
		params.Namespace,
		params.ScopeID,
		datasetID,
	)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type DatasetCaseAddResponse struct {
	CaseIDs            []string                   `json:"case_ids"             api:"required" format:"uuid"`
	CommitID           int64                      `json:"commit_id"            api:"required"`
	PublishOperationID string                     `json:"publish_operation_id" api:"required" format:"uuid"`
	JSON               datasetCaseAddResponseJSON `json:"-"`
}

// datasetCaseAddResponseJSON contains the JSON metadata for the struct
// [DatasetCaseAddResponse]
type datasetCaseAddResponseJSON struct {
	CaseIDs            apijson.Field
	CommitID           apijson.Field
	PublishOperationID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *DatasetCaseAddResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r datasetCaseAddResponseJSON) RawJSON() string {
	return r.raw
}

type DatasetCaseReviseResponse struct {
	CaseIDs            []string                      `json:"case_ids"             api:"required" format:"uuid"`
	CommitID           int64                         `json:"commit_id"            api:"required"`
	PublishOperationID string                        `json:"publish_operation_id" api:"required" format:"uuid"`
	JSON               datasetCaseReviseResponseJSON `json:"-"`
}

// datasetCaseReviseResponseJSON contains the JSON metadata for the struct
// [DatasetCaseReviseResponse]
type datasetCaseReviseResponseJSON struct {
	CaseIDs            apijson.Field
	CommitID           apijson.Field
	PublishOperationID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *DatasetCaseReviseResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r datasetCaseReviseResponseJSON) RawJSON() string {
	return r.raw
}

type DatasetCaseAddParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID param.Field[string]                     `path:"scope_id" api:"required"`
	Cases   param.Field[[]DatasetCaseAddParamsCase] `                api:"required" json:"cases"`
	// Derives an example key for each case from a hash of its input, so row comparison
	// can match cases by input. Each top-level extension field hashes by its identity,
	// which leaves out file locations. Numbers hash as float64, so integers that
	// differ only beyond 2^53 derive the same example key, and a number never matches
	// a string. Log numeric identifiers as strings. A case with a null input gets no
	// example key. Without it, a case logged without an example key matches only
	// itself, in versions that read its dataset.
	ExampleKeyFields param.Field[[]DatasetCaseAddParamsExampleKeyField] `json:"example_key_fields"`
}

func (r DatasetCaseAddParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DatasetCaseAddParamsCase struct {
	Attributes param.Field[map[string]interface{}] `json:"attributes"`
	// Reference to the case's example in external data, such as an S3 object key or
	// row index.
	//
	// - The service stores the reference but does not fetch the example.
	// - Example keys need not be unique. Row comparison matches cases by example key.
	// - A case with no input can use this reference to identify its example.
	//
	// Omit or send null when no example reference applies. Omit on every case when the
	// request sets example_key_fields.
	ExampleKey param.Field[string] `json:"example_key"`
	// Input data for this case, such as a prompt or feature values.
	//
	// For JSON objects:
	//
	//   - Top-level field names must contain 1 to 512 Unicode characters, with no
	//     leading or trailing whitespace.
	//   - All numeric fields are inferred as number, even whole-valued literals.
	//   - Queries use float64 numbers, which can round integers beyond 2^53. The stored
	//     JSON remains exact.
	//
	// Omit to store null.
	Input param.Field[CaseValueUnionParam] `json:"input"`
	// Output recorded for this case, such as a model response.
	//
	// For JSON objects:
	//
	//   - Top-level field names must contain 1 to 512 Unicode characters, with no
	//     leading or trailing whitespace.
	//   - All numeric fields are inferred as number, even whole-valued literals.
	//   - Queries use float64 numbers, which can round integers beyond 2^53. The stored
	//     JSON remains exact.
	//
	// Omit to store null.
	Output param.Field[CaseValueUnionParam] `json:"output"`
	// Optional reference to the production trace that produced this case. Stored
	// write-only on the case and resolved through the case production-trace endpoint
	// when the caller can read the target trace.
	ProductionTrace param.Field[DatasetCaseAddParamsCasesProductionTrace] `json:"production_trace"`
	// Tag names for this case. The service trims each name, drops repeats, and matches
	// names case-sensitively.
	Tags param.Field[[]string] `json:"tags"`
	// Trajectory to add this case to. It must belong to the same dataset. Omit or send
	// null for a case outside any trajectory.
	TrajectoryID param.Field[string] `json:"trajectory_id" format:"uuid"`
	// Model, agent, prompt, or checkpoint this case evaluates. Leading and trailing
	// whitespace are not allowed. Omit or send null when no variant applies.
	Variant param.Field[string] `json:"variant"`
}

func (r DatasetCaseAddParamsCase) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Optional reference to the production trace that produced this case. Stored
// write-only on the case and resolved through the case production-trace endpoint
// when the caller can read the target trace.
type DatasetCaseAddParamsCasesProductionTrace struct {
	// Entity that owns the production trace. No leading or trailing whitespace,
	// control characters, the names . and .., or any of / \ ? # : @ %.
	Entity param.Field[string] `json:"entity" api:"required"`
	// Project that owns the production trace. No leading or trailing whitespace,
	// control characters, the names . and .., or any of / \ ? # : @ %.
	Project param.Field[string] `json:"project" api:"required"`
	// Production trace identifier within the target project. Leading and trailing
	// whitespace and control characters are not allowed.
	TraceID param.Field[string] `json:"trace_id" api:"required"`
}

func (r DatasetCaseAddParamsCasesProductionTrace) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DatasetCaseAddParamsExampleKeyField string

const (
	DatasetCaseAddParamsExampleKeyFieldInput DatasetCaseAddParamsExampleKeyField = "input"
)

func (r DatasetCaseAddParamsExampleKeyField) IsKnown() bool {
	switch r {
	case DatasetCaseAddParamsExampleKeyFieldInput:
		return true
	}
	return false
}

type DatasetCaseReviseParams struct {
	// Namespace that assigned the scope reference.
	//
	// Defaults to "wandb" if not set.
	Namespace param.Field[string] `path:"namespace" api:"required"`
	// For wandb, use the internal W&B project ID. Resolve an entity/project path with
	// GET /v1/namespaces/wandb/projects/resolve. Percent-encode reserved characters so
	// the reference occupies one URL path segment. Only printable ASCII is accepted.
	//
	// Use [option.WithScopeID] on the client to set a global default for this field.
	ScopeID         param.Field[string] `path:"scope_id" api:"required"`
	CaseID          param.Field[string] `                api:"required" json:"case_id"           format:"uuid"`
	SourceVersionID param.Field[string] `                api:"required" json:"source_version_id" format:"uuid"`
	// Replacement input. Omit to keep the current input. Send null to clear it.
	Input param.Field[CaseValueUnionParam] `json:"input"`
	// Replacement expected output. Omit to keep the current output. Send null to clear
	// it.
	Output param.Field[CaseValueUnionParam] `json:"output"`
}

func (r DatasetCaseReviseParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
