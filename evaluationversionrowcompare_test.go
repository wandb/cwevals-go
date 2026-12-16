// File generated from our OpenAPI spec by Stainless.

package cwevals_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/wandb/cwevals-go"
	"github.com/wandb/cwevals-go/internal/testutil"
	"github.com/wandb/cwevals-go/option"
)

func TestEvaluationVersionRowCompareListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cwevals.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
		option.WithUsername("My Username"),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Evaluations.Versions.Rows.Compare.List(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationVersionRowCompareListParams{
			Namespace:              cwevals.F("wandb"),
			ScopeID:                cwevals.F("scope_id"),
			CompareTo:              cwevals.F([]string{"string"}),
			Columns:                cwevals.F("columns"),
			Cursor:                 cwevals.F("cursor"),
			DeltaChange:            cwevals.F(cwevals.EvaluationVersionRowCompareListParamsDeltaChangeImproved),
			DeltaHigherIsBetter:    cwevals.F(true),
			DeltaScore:             cwevals.F("delta_score"),
			Filter:                 cwevals.F("filter"),
			IncludeScoreAttributes: cwevals.F(true),
			Limit:                  cwevals.F(int64(1)),
			OrderBy:                cwevals.F("order_by"),
		},
	)
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationVersionRowCompareRollupsWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cwevals.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
		option.WithUsername("My Username"),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Evaluations.Versions.Rows.Compare.Rollups(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationVersionRowCompareRollupsParams{
			Namespace:           cwevals.F("wandb"),
			ScopeID:             cwevals.F("scope_id"),
			CompareTo:           cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
			DeltaChange:         cwevals.F(cwevals.EvaluationVersionRowCompareRollupsParamsDeltaChangeImproved),
			DeltaCompareTo:      cwevals.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			DeltaHigherIsBetter: cwevals.F(true),
			DeltaScore:          cwevals.F("delta_score"),
			ExcludedExamples:    cwevals.F([]string{"string"}),
			Field:               cwevals.F("field"),
			Filter:              cwevals.F("filter"),
			GroupBy:             cwevals.F(cwevals.EvaluationVersionRowCompareRollupsParamsGroupByInput),
		},
	)
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationVersionRowCompareSearchWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cwevals.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
		option.WithUsername("My Username"),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Evaluations.Versions.Rows.Compare.Search(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationVersionRowCompareSearchParams{
			Namespace:              cwevals.F("wandb"),
			ScopeID:                cwevals.F("scope_id"),
			CompareTo:              cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
			Columns:                cwevals.F("columns"),
			Cursor:                 cwevals.F("cursor"),
			DeltaChange:            cwevals.F(cwevals.EvaluationVersionRowCompareSearchParamsDeltaChangeImproved),
			DeltaCompareTo:         cwevals.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			DeltaHigherIsBetter:    cwevals.F(true),
			DeltaScore:             cwevals.F("delta_score"),
			Field:                  cwevals.F("field"),
			Filter:                 cwevals.F("filter"),
			GroupBy:                cwevals.F(cwevals.EvaluationVersionRowCompareSearchParamsGroupByInput),
			IncludeScoreAttributes: cwevals.F(true),
			Limit:                  cwevals.F(int64(1)),
			OrderBy:                cwevals.F("order_by"),
		},
	)
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationVersionRowCompareSummarizeWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cwevals.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
		option.WithUsername("My Username"),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Evaluations.Versions.Rows.Compare.Summarize(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationVersionRowCompareSummarizeParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
			CompareTo: cwevals.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Scores: cwevals.F([]cwevals.EvaluationVersionRowCompareSummarizeParamsScore{{
				Name:           cwevals.F("x"),
				HigherIsBetter: cwevals.F(true),
			}}),
			Filter: cwevals.F("filter"),
		},
	)
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
