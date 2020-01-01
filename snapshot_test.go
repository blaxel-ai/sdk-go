// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package blaxel_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/blaxel-ai/sdk-go"
	"github.com/blaxel-ai/sdk-go/internal/testutil"
	"github.com/blaxel-ai/sdk-go/option"
	"github.com/blaxel-ai/sdk-go/shared"
)

func TestSnapshotNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := blaxel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Snapshots.New(context.TODO(), blaxel.SnapshotNewParams{
		SandboxSnapshotRequest: blaxel.SandboxSnapshotRequestParam{
			Name: blaxel.String("my-snapshot"),
			Source: blaxel.SandboxSnapshotSourceParam{
				Name: "name",
				Kind: blaxel.SandboxSnapshotSourceKindSandbox,
			},
		},
	})
	if err != nil {
		var apierr *blaxel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSnapshotGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := blaxel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Snapshots.Get(context.TODO(), "snapshotName")
	if err != nil {
		var apierr *blaxel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSnapshotListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := blaxel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Snapshots.List(context.TODO(), blaxel.SnapshotListParams{
		Anchor: blaxel.SnapshotListParamsAnchorEnd,
		Cursor: blaxel.String("cursor"),
		Limit:  blaxel.Int(1),
		Q:      blaxel.String("q"),
		Sort:   blaxel.SnapshotListParamsSortCreatedAtDesc,
	})
	if err != nil {
		var apierr *blaxel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSnapshotDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := blaxel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.Snapshots.Delete(context.TODO(), "snapshotName")
	if err != nil {
		var apierr *blaxel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSnapshotForkWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := blaxel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Snapshots.Fork(
		context.TODO(),
		"snapshotName",
		blaxel.SnapshotForkParams{
			SandboxForkRequest: blaxel.SandboxForkRequestParam{
				TargetName:   "my-app",
				TargetType:   "application",
				CustomDomain: blaxel.String("customDomain"),
				Envs: []shared.EnvParam{{
					Name:   blaxel.String("MY_ENV_VAR"),
					Secret: blaxel.Bool(true),
					Value:  blaxel.String("my-value"),
				}},
				Labels: map[string]string{
					"foo": "string",
				},
				Lifecycle: blaxel.SandboxLifecycleParam{
					ExpirationPolicies: []blaxel.ExpirationPolicyParam{{
						Action: blaxel.ExpirationPolicyActionDelete,
						Type:   blaxel.ExpirationPolicyTypeTtlIdle,
						Value:  blaxel.String("24h"),
					}},
					TerminatedRetention: blaxel.String("24h"),
				},
				Port:       blaxel.Int(8080),
				Prefix:     blaxel.String("prefix"),
				SnapshotID: blaxel.String("snapshotId"),
				Traffic:    blaxel.Int(10),
				Volumes: []blaxel.VolumeAttachmentParam{{
					MountPath: blaxel.String("/mnt/data"),
					Name:      blaxel.String("my-volume"),
					ReadOnly:  blaxel.Bool(false),
					SizeMB:    blaxel.Int(102400),
					Type:      blaxel.VolumeAttachmentTypePersistent,
				}},
			},
		},
	)
	if err != nil {
		var apierr *blaxel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
