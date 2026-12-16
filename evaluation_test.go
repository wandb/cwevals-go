// File generated from our OpenAPI spec by Stainless.

package cwevals_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/wandb/cwevals-go"
	"github.com/wandb/cwevals-go/internal/testutil"
	"github.com/wandb/cwevals-go/option"
)

func TestEvaluationNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Evaluations.New(context.TODO(), cwevals.EvaluationNewParams{
		Namespace: cwevals.F("wandb"),
		ScopeID:   cwevals.F("scope_id"),
		Name:      cwevals.F("x"),
		Attributes: cwevals.F(map[string]interface{}{
			"foo": "bar",
		}),
		PrimaryTargetKind: cwevals.F(cwevals.EvaluationNewParamsPrimaryTargetKindCase),
		Source: cwevals.F[cwevals.EvaluationNewParamsSourceUnion](
			cwevals.EvaluationNewParamsSourceFixedEvaluationSource{
				DatasetVersionID: cwevals.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
				Kind:             cwevals.F(cwevals.EvaluationNewParamsSourceFixedEvaluationSourceKindFixed),
			},
		),
	})
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Evaluations.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationUpdateParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
			Attributes: cwevals.F(map[string]interface{}{
				"foo": "bar",
			}),
			Name: cwevals.F("x"),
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

func TestEvaluationListWithOptionalParams(t *testing.T) {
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
	_, err := client.Evaluations.List(context.TODO(), cwevals.EvaluationListParams{
		Namespace:     cwevals.F("wandb"),
		ScopeID:       cwevals.F("scope_id"),
		CreatedAfter:  cwevals.F(time.Now()),
		CreatedBefore: cwevals.F(time.Now()),
		CreatedWithin: cwevals.F("P366D"),
		Cursor:        cwevals.F("cursor"),
		DatasetID:     cwevals.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		DatasetIDs:    cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
		Filter:        cwevals.F("filter"),
		Limit:         cwevals.F(int64(1)),
		Name:          cwevals.F("x"),
		NameContains:  cwevals.F("x"),
		OwnOnly:       cwevals.F(true),
		Tags:          cwevals.F([]string{"string"}),
	})
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationDelete(t *testing.T) {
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
	err := client.Evaluations.Delete(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationDeleteParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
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

func TestEvaluationGet(t *testing.T) {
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
	_, err := client.Evaluations.Get(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationGetParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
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

func TestEvaluationGroupWithOptionalParams(t *testing.T) {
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
	_, err := client.Evaluations.Group(context.TODO(), cwevals.EvaluationGroupParams{
		Namespace:   cwevals.F("wandb"),
		ScopeID:     cwevals.F("scope_id"),
		GroupBy:     cwevals.F("x"),
		Aggregation: cwevals.F(cwevals.EvaluationGroupParamsAggregationMean),
		Cursor:      cwevals.F("cursor"),
		Filters: cwevals.F(cwevals.EvaluationGroupParamsFilters{
			CreatedAfter:  cwevals.F(time.Now()),
			CreatedBefore: cwevals.F(time.Now()),
			CreatedWithin: cwevals.F("P366D"),
			DatasetIDs:    cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
			Filter:        cwevals.F("filter"),
			NameContains:  cwevals.F("name_contains"),
			OwnOnly:       cwevals.F(true),
			Tags:          cwevals.F([]string{"string"}),
		}),
		Limit:   cwevals.F(int64(1)),
		Metrics: cwevals.F([]string{"string"}),
		ScorerVersions: cwevals.F(map[string]string{
			"foo": "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		}),
		Sort: cwevals.F(cwevals.EvaluationGroupParamsSort{
			Column:    cwevals.F("x"),
			Direction: cwevals.F(cwevals.EvaluationGroupParamsSortDirectionAsc),
		}),
		UnscoredReasonField: cwevals.F("unscored_reason_field"),
		Weighting:           cwevals.F(cwevals.EvaluationGroupParamsWeightingEqual),
	})
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationLog(t *testing.T) {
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
	_, err := client.Evaluations.Log(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationLogParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
			Results: cwevals.F([]cwevals.EvaluationLogParamsResult{{
				ExampleKey: cwevals.F("x"),
				Scores: cwevals.F(map[string]interface{}{
					"foo": "bar",
				}),
			}}),
			Variant: cwevals.F("x"),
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
