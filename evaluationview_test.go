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

func TestEvaluationViewNewWithOptionalParams(t *testing.T) {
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
	_, err := client.EvaluationViews.New(context.TODO(), cwevals.EvaluationViewNewParams{
		Namespace: cwevals.F("wandb"),
		ScopeID:   cwevals.F("scope_id"),
		Definition: cwevals.F(cwevals.EvaluationViewNewParamsDefinition{
			Columns: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionColumns{
				Hidden: cwevals.F([]string{"string"}),
				Order:  cwevals.F([]string{"string"}),
				Pinned: cwevals.F([]string{"string"}),
			}),
			Filters: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionFilters{
				AttributeFilters: cwevals.F([]cwevals.EvaluationViewNewParamsDefinitionFiltersAttributeFilter{{
					Field:  cwevals.F("x"),
					Values: cwevals.F([]string{"string"}),
				}}),
				CreatedAfter:  cwevals.F(time.Now()),
				CreatedBefore: cwevals.F(time.Now()),
				CreatedWithin: cwevals.F("P366D"),
				DatasetIDs:    cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
				Filter:        cwevals.F("filter"),
				MetricFilters: cwevals.F([]cwevals.EvaluationViewNewParamsDefinitionFiltersMetricFilter{{
					Metric: cwevals.F("x"),
					Max:    cwevals.F(0.000000),
					Min:    cwevals.F(0.000000),
				}}),
				NameContains: cwevals.F("name_contains"),
				OwnOnly:      cwevals.F(true),
				Tags:         cwevals.F([]string{"string"}),
			}),
			Grouping: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionGrouping{
				ColumnGroupBy: cwevals.F("x"),
				RowGroupBy:    cwevals.F([]string{"string"}),
			}),
			Metrics: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionMetrics{
				DefaultAggregation: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionMetricsDefaultAggregationMean),
				Settings: cwevals.F([]cwevals.EvaluationViewNewParamsDefinitionMetricsSetting{
					{
						Name: cwevals.F("x"),
						Aggregation: cwevals.F(
							cwevals.EvaluationViewNewParamsDefinitionMetricsSettingsAggregationMean,
						),
						HigherIsBetter: cwevals.F(true),
						MissingScores: cwevals.F(
							cwevals.EvaluationViewNewParamsDefinitionMetricsSettingsMissingScoresSkip,
						),
					},
				}),
			}),
			Sort: cwevals.F([]cwevals.EvaluationViewNewParamsDefinitionSort{{
				Column:    cwevals.F("x"),
				Direction: cwevals.F(cwevals.EvaluationViewNewParamsDefinitionSortDirectionAsc),
			}}),
		}),
		Name: cwevals.F("x"),
		Attributes: cwevals.F(map[string]interface{}{
			"foo": "bar",
		}),
	})
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationViewUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.EvaluationViews.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationViewUpdateParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
			Attributes: cwevals.F(map[string]interface{}{
				"foo": "bar",
			}),
			Definition: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinition{
				Columns: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinitionColumns{
					Hidden: cwevals.F([]string{"string"}),
					Order:  cwevals.F([]string{"string"}),
					Pinned: cwevals.F([]string{"string"}),
				}),
				Filters: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinitionFilters{
					AttributeFilters: cwevals.F([]cwevals.EvaluationViewUpdateParamsDefinitionFiltersAttributeFilter{{
						Field:  cwevals.F("x"),
						Values: cwevals.F([]string{"string"}),
					}}),
					CreatedAfter:  cwevals.F(time.Now()),
					CreatedBefore: cwevals.F(time.Now()),
					CreatedWithin: cwevals.F("P366D"),
					DatasetIDs:    cwevals.F([]string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"}),
					Filter:        cwevals.F("filter"),
					MetricFilters: cwevals.F([]cwevals.EvaluationViewUpdateParamsDefinitionFiltersMetricFilter{{
						Metric: cwevals.F("x"),
						Max:    cwevals.F(0.000000),
						Min:    cwevals.F(0.000000),
					}}),
					NameContains: cwevals.F("name_contains"),
					OwnOnly:      cwevals.F(true),
					Tags:         cwevals.F([]string{"string"}),
				}),
				Grouping: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinitionGrouping{
					ColumnGroupBy: cwevals.F("x"),
					RowGroupBy:    cwevals.F([]string{"string"}),
				}),
				Metrics: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinitionMetrics{
					DefaultAggregation: cwevals.F(
						cwevals.EvaluationViewUpdateParamsDefinitionMetricsDefaultAggregationMean,
					),
					Settings: cwevals.F([]cwevals.EvaluationViewUpdateParamsDefinitionMetricsSetting{
						{
							Name: cwevals.F("x"),
							Aggregation: cwevals.F(
								cwevals.EvaluationViewUpdateParamsDefinitionMetricsSettingsAggregationMean,
							),
							HigherIsBetter: cwevals.F(true),
							MissingScores: cwevals.F(
								cwevals.EvaluationViewUpdateParamsDefinitionMetricsSettingsMissingScoresSkip,
							),
						},
					}),
				}),
				Sort: cwevals.F([]cwevals.EvaluationViewUpdateParamsDefinitionSort{{
					Column:    cwevals.F("x"),
					Direction: cwevals.F(cwevals.EvaluationViewUpdateParamsDefinitionSortDirectionAsc),
				}}),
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

func TestEvaluationViewListWithOptionalParams(t *testing.T) {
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
	_, err := client.EvaluationViews.List(context.TODO(), cwevals.EvaluationViewListParams{
		Namespace: cwevals.F("wandb"),
		ScopeID:   cwevals.F("scope_id"),
		Cursor:    cwevals.F("cursor"),
		Limit:     cwevals.F(int64(1)),
		Sort:      cwevals.F(cwevals.EvaluationViewListParamsSortCreated),
		UsedOnly:  cwevals.F(true),
	})
	if err != nil {
		var apierr *cwevals.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEvaluationViewDelete(t *testing.T) {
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
	err := client.EvaluationViews.Delete(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationViewDeleteParams{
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

func TestEvaluationViewGet(t *testing.T) {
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
	_, err := client.EvaluationViews.Get(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationViewGetParams{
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

func TestEvaluationViewListEvaluationsWithOptionalParams(t *testing.T) {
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
	_, err := client.EvaluationViews.ListEvaluations(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationViewListEvaluationsParams{
			Namespace: cwevals.F("wandb"),
			ScopeID:   cwevals.F("scope_id"),
			Cursor:    cwevals.F("cursor"),
			Limit:     cwevals.F(int64(1)),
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

func TestEvaluationViewRecordUse(t *testing.T) {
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
	_, err := client.EvaluationViews.RecordUse(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		cwevals.EvaluationViewRecordUseParams{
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
