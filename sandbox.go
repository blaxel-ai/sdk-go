// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package blaxel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/blaxel-ai/sdk-go/internal/apijson"
	"github.com/blaxel-ai/sdk-go/internal/apiquery"
	shimjson "github.com/blaxel-ai/sdk-go/internal/encoding/json"
	"github.com/blaxel-ai/sdk-go/internal/requestconfig"
	"github.com/blaxel-ai/sdk-go/option"
	"github.com/blaxel-ai/sdk-go/packages/pagination"
	"github.com/blaxel-ai/sdk-go/packages/param"
	"github.com/blaxel-ai/sdk-go/packages/respjson"
	"github.com/blaxel-ai/sdk-go/shared"
)

// SandboxService contains methods and other services that help with interacting
// with the blaxel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSandboxService] method instead.
type SandboxService struct {
	Options    []option.RequestOption
	Schedules  SandboxScheduleService
	Process    SandboxProcessService
	Filesystem SandboxFilesystemService
	Codegen    SandboxCodegenService
	Snapshots  SandboxSnapshotService
	Previews   SandboxPreviewService
}

// NewSandboxService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSandboxService(opts ...option.RequestOption) (r SandboxService) {
	r = SandboxService{}
	r.Options = opts
	r.Schedules = NewSandboxScheduleService(opts...)
	r.Process = NewSandboxProcessService(opts...)
	r.Filesystem = NewSandboxFilesystemService(opts...)
	r.Codegen = NewSandboxCodegenService(opts...)
	r.Snapshots = NewSandboxSnapshotService(opts...)
	r.Previews = NewSandboxPreviewService(opts...)
	return
}

// Creates a new sandbox VM for secure AI code execution. Sandboxes automatically
// scale to zero when idle and resume instantly, preserving memory state including
// running processes and filesystem.
func (r *SandboxService) New(ctx context.Context, params SandboxNewParams, opts ...option.RequestOption) (res *Sandbox, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sandboxes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns detailed information about a sandbox including its configuration,
// attached volumes, lifecycle policies, and API endpoint URL.
func (r *SandboxService) Get(ctx context.Context, sandboxName string, opts ...option.RequestOption) (res *Sandbox, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxName == "" {
		err = errors.New("missing required sandboxName parameter")
		return nil, err
	}
	path := fmt.Sprintf("sandboxes/%s", sandboxName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates a sandbox's configuration. Note that certain changes (like image or
// memory) may reset the sandbox state. Use lifecycle policies to control automatic
// cleanup.
func (r *SandboxService) Update(ctx context.Context, sandboxName string, body SandboxUpdateParams, opts ...option.RequestOption) (res *Sandbox, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxName == "" {
		err = errors.New("missing required sandboxName parameter")
		return nil, err
	}
	path := fmt.Sprintf("sandboxes/%s", sandboxName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns sandboxes in the workspace. Each sandbox includes its configuration,
// status, and endpoint URL. Terminated sandboxes are hidden by default; pass
// `showTerminated=true` to include them. Starting with API version 2026-04-28 the
// response is wrapped in `{data, meta}` and supports cursor pagination via the
// `cursor` and `limit` query parameters; older versions keep returning a bare
// array of all sandboxes.
func (r *SandboxService) List(ctx context.Context, query SandboxListParams, opts ...option.RequestOption) (res *pagination.CursorPage[Sandbox], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "sandboxes"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Returns sandboxes in the workspace. Each sandbox includes its configuration,
// status, and endpoint URL. Terminated sandboxes are hidden by default; pass
// `showTerminated=true` to include them. Starting with API version 2026-04-28 the
// response is wrapped in `{data, meta}` and supports cursor pagination via the
// `cursor` and `limit` query parameters; older versions keep returning a bare
// array of all sandboxes.
func (r *SandboxService) ListAutoPaging(ctx context.Context, query SandboxListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[Sandbox] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Permanently deletes a sandbox and all its data. If no volumes are attached, this
// guarantees zero data retention (ZDR). This action cannot be undone.
func (r *SandboxService) Delete(ctx context.Context, sandboxName string, opts ...option.RequestOption) (res *Sandbox, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxName == "" {
		err = errors.New("missing required sandboxName parameter")
		return nil, err
	}
	path := fmt.Sprintf("sandboxes/%s", sandboxName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Returns all pre-built sandbox templates available in the Blaxel Hub. These
// include popular development environments with pre-installed tools and
// frameworks.
func (r *SandboxService) GetHub(ctx context.Context, opts ...option.RequestOption) (res *[]SandboxGetHubResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sandbox/hub"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Expiration policy for automatic sandbox cleanup based on time conditions
type ExpirationPolicy struct {
	// Action to take when the expiration condition is met
	//
	// Any of "delete".
	Action ExpirationPolicyAction `json:"action"`
	// Type of expiration policy: ttl-idle (delete after inactivity), ttl-max-age
	// (delete after total lifetime), or date (delete at specific time)
	//
	// Any of "ttl-idle", "ttl-max-age", "date".
	Type ExpirationPolicyType `json:"type"`
	// Duration value for TTL policies (e.g., '30m', '24h', '7d'; minimum '60s' for
	// ttl-idle, '5m' for ttl-max-age) or ISO 8601 date for date policies
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExpirationPolicy) RawJSON() string { return r.JSON.raw }
func (r *ExpirationPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ExpirationPolicy to a ExpirationPolicyParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ExpirationPolicyParam.Overrides()
func (r ExpirationPolicy) ToParam() ExpirationPolicyParam {
	return param.Override[ExpirationPolicyParam](json.RawMessage(r.RawJSON()))
}

// Action to take when the expiration condition is met
type ExpirationPolicyAction string

const (
	ExpirationPolicyActionDelete ExpirationPolicyAction = "delete"
)

// Type of expiration policy: ttl-idle (delete after inactivity), ttl-max-age
// (delete after total lifetime), or date (delete at specific time)
type ExpirationPolicyType string

const (
	ExpirationPolicyTypeTtlIdle   ExpirationPolicyType = "ttl-idle"
	ExpirationPolicyTypeTtlMaxAge ExpirationPolicyType = "ttl-max-age"
	ExpirationPolicyTypeDate      ExpirationPolicyType = "date"
)

// Expiration policy for automatic sandbox cleanup based on time conditions
type ExpirationPolicyParam struct {
	// Duration value for TTL policies (e.g., '30m', '24h', '7d'; minimum '60s' for
	// ttl-idle, '5m' for ttl-max-age) or ISO 8601 date for date policies
	Value param.Opt[string] `json:"value,omitzero"`
	// Action to take when the expiration condition is met
	//
	// Any of "delete".
	Action ExpirationPolicyAction `json:"action,omitzero"`
	// Type of expiration policy: ttl-idle (delete after inactivity), ttl-max-age
	// (delete after total lifetime), or date (delete at specific time)
	//
	// Any of "ttl-idle", "ttl-max-age", "date".
	Type ExpirationPolicyType `json:"type,omitzero"`
	paramObj
}

func (r ExpirationPolicyParam) MarshalJSON() (data []byte, err error) {
	type shadow ExpirationPolicyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ExpirationPolicyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A port for a resource
type Port struct {
	// The target port of the port
	Target int64 `json:"target" api:"required"`
	// The name of the port
	Name string `json:"name"`
	// The protocol of the port
	//
	// Any of "HTTP", "TCP", "UDP", "TLS".
	Protocol PortProtocol `json:"protocol"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Name        respjson.Field
		Protocol    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Port) RawJSON() string { return r.JSON.raw }
func (r *Port) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Port to a PortParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PortParam.Overrides()
func (r Port) ToParam() PortParam {
	return param.Override[PortParam](json.RawMessage(r.RawJSON()))
}

// The protocol of the port
type PortProtocol string

const (
	PortProtocolHTTP PortProtocol = "HTTP"
	PortProtocolTcp  PortProtocol = "TCP"
	PortProtocolUdp  PortProtocol = "UDP"
	PortProtocolTls  PortProtocol = "TLS"
)

// A port for a resource
//
// The property Target is required.
type PortParam struct {
	// The target port of the port
	Target int64 `json:"target" api:"required"`
	// The name of the port
	Name param.Opt[string] `json:"name,omitzero"`
	// The protocol of the port
	//
	// Any of "HTTP", "TCP", "UDP", "TLS".
	Protocol PortProtocol `json:"protocol,omitzero"`
	paramObj
}

func (r PortParam) MarshalJSON() (data []byte, err error) {
	type shadow PortParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PortParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightweight virtual machine for secure AI code execution. Sandboxes resume from
// standby in under 25ms and automatically scale to zero after inactivity,
// preserving memory state including running processes and filesystem.
type Sandbox struct {
	// Common metadata fields shared by all Blaxel resources including name, labels,
	// timestamps, and ownership information
	Metadata Metadata `json:"metadata" api:"required"`
	// Configuration for a sandbox including its image, memory, ports, region, and
	// lifecycle policies
	Spec SandboxSpec `json:"spec" api:"required"`
	// State of the filesystem archive of a sandbox. An archive holds the writable
	// filesystem changes and the process configurations of the sandbox, not its
	// memory, so restoring it produces a sandbox with the same disk state and freshly
	// started processes.
	Archive SandboxArchive `json:"archive"`
	// Infrastructure failures recorded on the sandbox, oldest first (read-only,
	// managed by the system)
	Errors []SandboxError `json:"errors"`
	// Events happening on a resource deployed on Blaxel
	Events []CoreEvent `json:"events"`
	// Time in seconds until the sandbox is automatically deleted based on TTL and
	// lifecycle policies. Only present for sandboxes with lifecycle configured.
	ExpiresIn int64 `json:"expiresIn"`
	// The sandbox (and snapshot, when there was one) a forked sandbox was created
	// from. It is a link kept for context: the fork does not depend on either, and
	// both may have been deleted since.
	ForkedFrom SandboxForkedFrom `json:"forkedFrom"`
	// Last time the sandbox was used (read-only, managed by the system)
	LastUsedAt string `json:"lastUsedAt"`
	// Infrastructure generation this sandbox is deployed on (mk3.0 or mk3.1).
	NodeGeneration string `json:"nodeGeneration"`
	// Current state of the sandbox (read-only, managed by the system)
	//
	// Any of "RUNNING", "STANDBY".
	State SandboxState `json:"state"`
	// Deployment status of a resource deployed on Blaxel
	//
	// Any of "DELETING", "TERMINATED", "FAILED", "DEACTIVATED", "DEACTIVATING",
	// "UPLOADING", "BUILDING", "DEPLOYING", "DEPLOYED", "BUILT", "ARCHIVING",
	// "ARCHIVED", "UNARCHIVING".
	Status Status `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Metadata       respjson.Field
		Spec           respjson.Field
		Archive        respjson.Field
		Errors         respjson.Field
		Events         respjson.Field
		ExpiresIn      respjson.Field
		ForkedFrom     respjson.Field
		LastUsedAt     respjson.Field
		NodeGeneration respjson.Field
		State          respjson.Field
		Status         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Sandbox) RawJSON() string { return r.JSON.raw }
func (r *Sandbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Sandbox to a SandboxParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SandboxParam.Overrides()
func (r Sandbox) ToParam() SandboxParam {
	return param.Override[SandboxParam](json.RawMessage(r.RawJSON()))
}

// State of the filesystem archive of a sandbox. An archive holds the writable
// filesystem changes and the process configurations of the sandbox, not its
// memory, so restoring it produces a sandbox with the same disk state and freshly
// started processes.
type SandboxArchive struct {
	// When the archive was created (read-only)
	CreatedAt string `json:"createdAt"`
	// Infrastructure generation the archive was taken from (read-only)
	Generation string `json:"generation"`
	// Storage key of the archive (read-only)
	Key string `json:"key"`
	// Progress of the restore of a sandbox archive. A restore writes the archived
	// filesystem over the image the sandbox booted from, which takes as long as the
	// archive is big; the sandbox answers and its terminal is reachable throughout,
	// but nothing may write to its filesystem until the restore is done.
	Restore SandboxArchiveRestore `json:"restore"`
	// When the restore of the archive started, while the sandbox is being unarchived
	// (read-only)
	RestoreStartedAt string `json:"restoreStartedAt"`
	// Size of the archive in bytes (read-only)
	Size int64 `json:"size"`
	// When the archive was started, while the filesystem of the sandbox is still being
	// uploaded (read-only)
	StartedAt string `json:"startedAt"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt        respjson.Field
		Generation       respjson.Field
		Key              respjson.Field
		Restore          respjson.Field
		RestoreStartedAt respjson.Field
		Size             respjson.Field
		StartedAt        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxArchive) RawJSON() string { return r.JSON.raw }
func (r *SandboxArchive) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Progress of the restore of a sandbox archive. A restore writes the archived
// filesystem over the image the sandbox booted from, which takes as long as the
// archive is big; the sandbox answers and its terminal is reachable throughout,
// but nothing may write to its filesystem until the restore is done.
type SandboxArchiveRestore struct {
	// Number of files restored so far (read-only)
	Files int64 `json:"files"`
	// Bytes of the archive restored so far (read-only)
	RestoredBytes int64 `json:"restoredBytes"`
	// Phase of the restore (read-only)
	//
	// Any of "downloading", "extracting", "relaunching", "succeeded", "failed".
	State string `json:"state"`
	// Total size of the archive being restored in bytes, absent when the store did not
	// announce it (read-only)
	TotalBytes int64 `json:"totalBytes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Files         respjson.Field
		RestoredBytes respjson.Field
		State         respjson.Field
		TotalBytes    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxArchiveRestore) RawJSON() string { return r.JSON.raw }
func (r *SandboxArchiveRestore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Infrastructure failure the compute plane reported for a sandbox
type SandboxError struct {
	// Stable code of the failure pattern
	Code string `json:"code"`
	// Whether the failure was terminal, putting the sandbox in FAILED, as opposed to
	// being cleared by a restart
	Fatal bool `json:"fatal"`
	// Instance the failure was reported for
	Instance string `json:"instance"`
	// Reason reported with the failure
	Message string `json:"message"`
	// Time at which the failure was recorded
	Time string `json:"time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Fatal       respjson.Field
		Instance    respjson.Field
		Message     respjson.Field
		Time        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxError) RawJSON() string { return r.JSON.raw }
func (r *SandboxError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The sandbox (and snapshot, when there was one) a forked sandbox was created
// from. It is a link kept for context: the fork does not depend on either, and
// both may have been deleted since.
type SandboxForkedFrom struct {
	// Name of the sandbox the fork was created from. For a fork of a snapshot, the
	// sandbox that snapshot was captured from.
	Sandbox string `json:"sandbox"`
	// Identifier of the snapshot the fork was created from. Empty when the fork copied
	// the source sandbox's live state directly.
	SnapshotID string `json:"snapshotId"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sandbox     respjson.Field
		SnapshotID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxForkedFrom) RawJSON() string { return r.JSON.raw }
func (r *SandboxForkedFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current state of the sandbox (read-only, managed by the system)
type SandboxState string

const (
	SandboxStateRunning SandboxState = "RUNNING"
	SandboxStateStandby SandboxState = "STANDBY"
)

// Lightweight virtual machine for secure AI code execution. Sandboxes resume from
// standby in under 25ms and automatically scale to zero after inactivity,
// preserving memory state including running processes and filesystem.
//
// The properties Metadata, Spec are required.
type SandboxParam struct {
	// Common metadata fields shared by all Blaxel resources including name, labels,
	// timestamps, and ownership information
	Metadata MetadataParam `json:"metadata,omitzero" api:"required"`
	// Configuration for a sandbox including its image, memory, ports, region, and
	// lifecycle policies
	Spec SandboxSpecParam `json:"spec,omitzero" api:"required"`
	// State of the filesystem archive of a sandbox. An archive holds the writable
	// filesystem changes and the process configurations of the sandbox, not its
	// memory, so restoring it produces a sandbox with the same disk state and freshly
	// started processes.
	Archive SandboxArchiveParam `json:"archive,omitzero"`
	// The sandbox (and snapshot, when there was one) a forked sandbox was created
	// from. It is a link kept for context: the fork does not depend on either, and
	// both may have been deleted since.
	ForkedFrom SandboxForkedFromParam `json:"forkedFrom,omitzero"`
	paramObj
}

func (r SandboxParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// State of the filesystem archive of a sandbox. An archive holds the writable
// filesystem changes and the process configurations of the sandbox, not its
// memory, so restoring it produces a sandbox with the same disk state and freshly
// started processes.
type SandboxArchiveParam struct {
	// Progress of the restore of a sandbox archive. A restore writes the archived
	// filesystem over the image the sandbox booted from, which takes as long as the
	// archive is big; the sandbox answers and its terminal is reachable throughout,
	// but nothing may write to its filesystem until the restore is done.
	Restore SandboxArchiveRestoreParam `json:"restore,omitzero"`
	paramObj
}

func (r SandboxArchiveParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxArchiveParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxArchiveParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Progress of the restore of a sandbox archive. A restore writes the archived
// filesystem over the image the sandbox booted from, which takes as long as the
// archive is big; the sandbox answers and its terminal is reachable throughout,
// but nothing may write to its filesystem until the restore is done.
type SandboxArchiveRestoreParam struct {
	paramObj
}

func (r SandboxArchiveRestoreParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxArchiveRestoreParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxArchiveRestoreParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Infrastructure failure the compute plane reported for a sandbox
type SandboxErrorParam struct {
	// Stable code of the failure pattern
	Code param.Opt[string] `json:"code,omitzero"`
	// Whether the failure was terminal, putting the sandbox in FAILED, as opposed to
	// being cleared by a restart
	Fatal param.Opt[bool] `json:"fatal,omitzero"`
	// Instance the failure was reported for
	Instance param.Opt[string] `json:"instance,omitzero"`
	// Reason reported with the failure
	Message param.Opt[string] `json:"message,omitzero"`
	// Time at which the failure was recorded
	Time param.Opt[string] `json:"time,omitzero"`
	paramObj
}

func (r SandboxErrorParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxErrorParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The sandbox (and snapshot, when there was one) a forked sandbox was created
// from. It is a link kept for context: the fork does not depend on either, and
// both may have been deleted since.
type SandboxForkedFromParam struct {
	// Name of the sandbox the fork was created from. For a fork of a snapshot, the
	// sandbox that snapshot was captured from.
	Sandbox param.Opt[string] `json:"sandbox,omitzero"`
	// Identifier of the snapshot the fork was created from. Empty when the fork copied
	// the source sandbox's live state directly.
	SnapshotID param.Opt[string] `json:"snapshotId,omitzero"`
	paramObj
}

func (r SandboxForkedFromParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxForkedFromParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxForkedFromParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lifecycle configuration controlling automatic sandbox deletion based on idle
// time, max age, or specific dates
type SandboxLifecycle struct {
	// List of expiration policies. Multiple policies can be combined; whichever
	// condition is met first triggers the action.
	ExpirationPolicies []ExpirationPolicy `json:"expirationPolicies"`
	// Duration to keep the sandbox record after termination for log access (e.g.,
	// '1h', '24h', '7d'). Defaults to 5m. Subject to maximum quota limits.
	TerminatedRetention string `json:"terminatedRetention"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpirationPolicies  respjson.Field
		TerminatedRetention respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxLifecycle) RawJSON() string { return r.JSON.raw }
func (r *SandboxLifecycle) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SandboxLifecycle to a SandboxLifecycleParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SandboxLifecycleParam.Overrides()
func (r SandboxLifecycle) ToParam() SandboxLifecycleParam {
	return param.Override[SandboxLifecycleParam](json.RawMessage(r.RawJSON()))
}

// Lifecycle configuration controlling automatic sandbox deletion based on idle
// time, max age, or specific dates
type SandboxLifecycleParam struct {
	// Duration to keep the sandbox record after termination for log access (e.g.,
	// '1h', '24h', '7d'). Defaults to 5m. Subject to maximum quota limits.
	TerminatedRetention param.Opt[string] `json:"terminatedRetention,omitzero"`
	// List of expiration policies. Multiple policies can be combined; whichever
	// condition is met first triggers the action.
	ExpirationPolicies []ExpirationPolicyParam `json:"expirationPolicies,omitzero"`
	paramObj
}

func (r SandboxLifecycleParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxLifecycleParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxLifecycleParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Network configuration for a sandbox including subnet, firewall rulesets, domain
// filtering, egress IP binding, and proxy settings
type SandboxNetwork struct {
	// Deprecated: use proxy.allowedDomains instead. List of allowed external domains
	// (allowlist). Kept for backward compatibility.
	AllowedDomains []string `json:"allowedDomains"`
	// Egress configuration for routing sandbox outbound traffic through a dedicated IP
	// gateway
	Egress SandboxNetworkEgress `json:"egress"`
	// Firewall configuration specifying which network lockdown rulesets to apply.
	// Valid rulesets are "default" (no-op), "proxy" (restrict egress to proxy), and
	// "dedicated-ip" (restrict egress to dedicated IP gateway).
	Firewall SandboxNetworkFirewall `json:"firewall"`
	// Deprecated: use proxy.forbiddenDomains instead. List of forbidden external
	// domains (denylist). Kept for backward compatibility.
	ForbiddenDomains []string `json:"forbiddenDomains"`
	// Proxy configuration for routing sandbox HTTP traffic through the platform proxy
	// with MITM inspection and per-destination header/body injection
	Proxy SandboxNetworkProxy `json:"proxy"`
	// Subnet name for the sandbox. Takes priority over any subnet derived from egress
	// config. Defaults to "default" when absent.
	Subnet string `json:"subnet"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AllowedDomains   respjson.Field
		Egress           respjson.Field
		Firewall         respjson.Field
		ForbiddenDomains respjson.Field
		Proxy            respjson.Field
		Subnet           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetwork) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetwork) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SandboxNetwork to a SandboxNetworkParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SandboxNetworkParam.Overrides()
func (r SandboxNetwork) ToParam() SandboxNetworkParam {
	return param.Override[SandboxNetworkParam](json.RawMessage(r.RawJSON()))
}

// Egress configuration for routing sandbox outbound traffic through a dedicated IP
// gateway
type SandboxNetworkEgress struct {
	// Name of the egress gateway to route traffic through. The gateway must exist in
	// the default VPC. Refused on a sandbox its workspace forces on the network proxy
	// (spec.network.proxy.forced).
	Gateway string `json:"gateway"`
	// Egress mode. Use 'dedicated' for a dedicated egress IP.
	Mode string `json:"mode"`
	// Per-destination egress policies (not yet supported)
	Policies []SandboxNetworkEgressPolicy `json:"policies"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Gateway     respjson.Field
		Mode        respjson.Field
		Policies    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkEgress) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkEgress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Egress policy routing specific destinations through dedicated or shared gateways
// (not yet supported)
type SandboxNetworkEgressPolicy struct {
	// Destination domains or IPs this policy applies to
	Destinations []string `json:"destinations"`
	// Egress mode for these destinations (dedicated or shared)
	Mode string `json:"mode"`
	// Name of this egress policy
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Destinations respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkEgressPolicy) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkEgressPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Firewall configuration specifying which network lockdown rulesets to apply.
// Valid rulesets are "default" (no-op), "proxy" (restrict egress to proxy), and
// "dedicated-ip" (restrict egress to dedicated IP gateway).
type SandboxNetworkFirewall struct {
	// List of firewall rulesets to apply. Valid values: "default" (no-op), "proxy"
	// (restrict egress to proxy), "dedicated-ip" (restrict egress to dedicated IP
	// gateway).
	Rulesets []string `json:"rulesets"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Rulesets    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkFirewall) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkFirewall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Proxy configuration for routing sandbox HTTP traffic through the platform proxy
// with MITM inspection and per-destination header/body injection
type SandboxNetworkProxy struct {
	// List of allowed external domains (allowlist). When set, only these domains are
	// reachable. Supports wildcards (e.g. \*.s3.amazonaws.com).
	AllowedDomains []string `json:"allowedDomains"`
	// Domains that bypass the proxy entirely via the NO_PROXY directive. Traffic to
	// these destinations goes direct, not through the CONNECT tunnel. Supports
	// wildcards. Note that localhost, private ranges (10.0.0.0/8, 172.16.0.0/12,
	// 192.168.0.0/16), 169.254.169.254, .local and .internal are always bypassed by
	// default.
	Bypass []string `json:"bypass"`
	// List of forbidden external domains (denylist). When set, all domains except
	// these are reachable. Supports wildcards (e.g. \*.malware.com). If both
	// allowedDomains and forbiddenDomains are set, allowedDomains takes precedence.
	ForbiddenDomains []string `json:"forbiddenDomains"`
	// True when the workspace's proxy mode (runtime.sandbox.proxyMode "forced") put
	// this sandbox on the proxy when it was created. The sandbox then runs through the
	// proxy even with no other network proxy setting, and has the "proxy" firewall
	// ruleset whatever spec.network.firewall says: its outbound traffic that does not
	// go through the proxy is dropped, except to private addresses. An update cannot
	// take it off or give it an egress gateway (spec.network.egress.gateway). Its fork
	// to a sandbox is forced too and starts with the same firewall; it cannot be
	// forked to an application. Set by the platform.
	Forced bool `json:"forced"`
	// Name of the proxy the sandbox uses, in its own VPC and region. Left out, the
	// sandbox uses the default proxy of its region. Preview: requires the
	// agent-proxy-v2 feature.
	Name string `json:"name"`
	// Per-destination routing rules with header/body injection and secrets. Use
	// destinations ["*"] for global rules that apply to all destinations.
	Routing []SandboxNetworkProxyRouting `json:"routing"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AllowedDomains   respjson.Field
		Bypass           respjson.Field
		ForbiddenDomains respjson.Field
		Forced           respjson.Field
		Name             respjson.Field
		Routing          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkProxy) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkProxy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Routing rule that injects headers and body fields into requests matching the
// given destinations. Use destinations ["*"] for a global rule that applies to all
// proxied traffic.
type SandboxNetworkProxyRouting struct {
	// Body fields to inject into matching requests. Values may contain {{SECRET:name}}
	// references resolved from this rule's secrets.
	Body map[string]string `json:"body"`
	// Destination domains this rule applies to. Use ["*"] for a global rule that
	// matches all destinations.
	Destinations []string `json:"destinations"`
	// Headers to inject into matching requests. Values may contain {{SECRET:name}}
	// references resolved from this rule's secrets.
	Headers map[string]string `json:"headers"`
	// Named secret values for this routing rule, referenced in headers/body via
	// {{SECRET:name}}. Stored encrypted at rest. Write-only: never returned in API
	// responses.
	Secrets map[string]string `json:"secrets"`
	// Standby behavior applied by the platform proxy while a matching request waits on
	// its upstream response headers. Preview: requires the sandbox-standby feature on
	// the workspace (listed by GET /features once enabled).
	Standby SandboxNetworkProxyRoutingStandby `json:"standby"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body         respjson.Field
		Destinations respjson.Field
		Headers      respjson.Field
		Secrets      respjson.Field
		Standby      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkProxyRouting) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkProxyRouting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standby behavior applied by the platform proxy while a matching request waits on
// its upstream response headers. Preview: requires the sandbox-standby feature on
// the workspace (listed by GET /features once enabled).
type SandboxNetworkProxyRoutingStandby struct {
	// Seconds a matching request must wait on its upstream response before the sandbox
	// is put in standby. Defaults to 1.
	AfterSeconds int64 `json:"afterSeconds"`
	// Whether to put the sandbox in standby while a matching request waits on its
	// upstream response
	Enabled bool `json:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AfterSeconds respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxNetworkProxyRoutingStandby) RawJSON() string { return r.JSON.raw }
func (r *SandboxNetworkProxyRoutingStandby) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Network configuration for a sandbox including subnet, firewall rulesets, domain
// filtering, egress IP binding, and proxy settings
type SandboxNetworkParam struct {
	// Subnet name for the sandbox. Takes priority over any subnet derived from egress
	// config. Defaults to "default" when absent.
	Subnet param.Opt[string] `json:"subnet,omitzero"`
	// Deprecated: use proxy.allowedDomains instead. List of allowed external domains
	// (allowlist). Kept for backward compatibility.
	AllowedDomains []string `json:"allowedDomains,omitzero"`
	// Egress configuration for routing sandbox outbound traffic through a dedicated IP
	// gateway
	Egress SandboxNetworkEgressParam `json:"egress,omitzero"`
	// Firewall configuration specifying which network lockdown rulesets to apply.
	// Valid rulesets are "default" (no-op), "proxy" (restrict egress to proxy), and
	// "dedicated-ip" (restrict egress to dedicated IP gateway).
	Firewall SandboxNetworkFirewallParam `json:"firewall,omitzero"`
	// Deprecated: use proxy.forbiddenDomains instead. List of forbidden external
	// domains (denylist). Kept for backward compatibility.
	ForbiddenDomains []string `json:"forbiddenDomains,omitzero"`
	// Proxy configuration for routing sandbox HTTP traffic through the platform proxy
	// with MITM inspection and per-destination header/body injection
	Proxy SandboxNetworkProxyParam `json:"proxy,omitzero"`
	paramObj
}

func (r SandboxNetworkParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Egress configuration for routing sandbox outbound traffic through a dedicated IP
// gateway
type SandboxNetworkEgressParam struct {
	// Name of the egress gateway to route traffic through. The gateway must exist in
	// the default VPC. Refused on a sandbox its workspace forces on the network proxy
	// (spec.network.proxy.forced).
	Gateway param.Opt[string] `json:"gateway,omitzero"`
	// Egress mode. Use 'dedicated' for a dedicated egress IP.
	Mode param.Opt[string] `json:"mode,omitzero"`
	// Per-destination egress policies (not yet supported)
	Policies []SandboxNetworkEgressPolicyParam `json:"policies,omitzero"`
	paramObj
}

func (r SandboxNetworkEgressParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkEgressParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkEgressParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Egress policy routing specific destinations through dedicated or shared gateways
// (not yet supported)
type SandboxNetworkEgressPolicyParam struct {
	// Egress mode for these destinations (dedicated or shared)
	Mode param.Opt[string] `json:"mode,omitzero"`
	// Name of this egress policy
	Name param.Opt[string] `json:"name,omitzero"`
	// Destination domains or IPs this policy applies to
	Destinations []string `json:"destinations,omitzero"`
	paramObj
}

func (r SandboxNetworkEgressPolicyParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkEgressPolicyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkEgressPolicyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Firewall configuration specifying which network lockdown rulesets to apply.
// Valid rulesets are "default" (no-op), "proxy" (restrict egress to proxy), and
// "dedicated-ip" (restrict egress to dedicated IP gateway).
type SandboxNetworkFirewallParam struct {
	// List of firewall rulesets to apply. Valid values: "default" (no-op), "proxy"
	// (restrict egress to proxy), "dedicated-ip" (restrict egress to dedicated IP
	// gateway).
	Rulesets []string `json:"rulesets,omitzero"`
	paramObj
}

func (r SandboxNetworkFirewallParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkFirewallParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkFirewallParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Proxy configuration for routing sandbox HTTP traffic through the platform proxy
// with MITM inspection and per-destination header/body injection
type SandboxNetworkProxyParam struct {
	// Name of the proxy the sandbox uses, in its own VPC and region. Left out, the
	// sandbox uses the default proxy of its region. Preview: requires the
	// agent-proxy-v2 feature.
	Name param.Opt[string] `json:"name,omitzero"`
	// List of allowed external domains (allowlist). When set, only these domains are
	// reachable. Supports wildcards (e.g. \*.s3.amazonaws.com).
	AllowedDomains []string `json:"allowedDomains,omitzero"`
	// Domains that bypass the proxy entirely via the NO_PROXY directive. Traffic to
	// these destinations goes direct, not through the CONNECT tunnel. Supports
	// wildcards. Note that localhost, private ranges (10.0.0.0/8, 172.16.0.0/12,
	// 192.168.0.0/16), 169.254.169.254, .local and .internal are always bypassed by
	// default.
	Bypass []string `json:"bypass,omitzero"`
	// List of forbidden external domains (denylist). When set, all domains except
	// these are reachable. Supports wildcards (e.g. \*.malware.com). If both
	// allowedDomains and forbiddenDomains are set, allowedDomains takes precedence.
	ForbiddenDomains []string `json:"forbiddenDomains,omitzero"`
	// Per-destination routing rules with header/body injection and secrets. Use
	// destinations ["*"] for global rules that apply to all destinations.
	Routing []SandboxNetworkProxyRoutingParam `json:"routing,omitzero"`
	paramObj
}

func (r SandboxNetworkProxyParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkProxyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkProxyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Routing rule that injects headers and body fields into requests matching the
// given destinations. Use destinations ["*"] for a global rule that applies to all
// proxied traffic.
type SandboxNetworkProxyRoutingParam struct {
	// Body fields to inject into matching requests. Values may contain {{SECRET:name}}
	// references resolved from this rule's secrets.
	Body map[string]string `json:"body,omitzero"`
	// Destination domains this rule applies to. Use ["*"] for a global rule that
	// matches all destinations.
	Destinations []string `json:"destinations,omitzero"`
	// Headers to inject into matching requests. Values may contain {{SECRET:name}}
	// references resolved from this rule's secrets.
	Headers map[string]string `json:"headers,omitzero"`
	// Named secret values for this routing rule, referenced in headers/body via
	// {{SECRET:name}}. Stored encrypted at rest. Write-only: never returned in API
	// responses.
	Secrets map[string]string `json:"secrets,omitzero"`
	// Standby behavior applied by the platform proxy while a matching request waits on
	// its upstream response headers. Preview: requires the sandbox-standby feature on
	// the workspace (listed by GET /features once enabled).
	Standby SandboxNetworkProxyRoutingStandbyParam `json:"standby,omitzero"`
	paramObj
}

func (r SandboxNetworkProxyRoutingParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkProxyRoutingParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkProxyRoutingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standby behavior applied by the platform proxy while a matching request waits on
// its upstream response headers. Preview: requires the sandbox-standby feature on
// the workspace (listed by GET /features once enabled).
type SandboxNetworkProxyRoutingStandbyParam struct {
	// Seconds a matching request must wait on its upstream response before the sandbox
	// is put in standby. Defaults to 1.
	AfterSeconds param.Opt[int64] `json:"afterSeconds,omitzero"`
	// Whether to put the sandbox in standby while a matching request waits on its
	// upstream response
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r SandboxNetworkProxyRoutingStandbyParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxNetworkProxyRoutingStandbyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxNetworkProxyRoutingStandbyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Runtime configuration defining how the sandbox VM is provisioned and its
// resource limits
type SandboxRuntime struct {
	// Maximum share of the sandbox memory its filesystem can use, in percent (10-95).
	// The filesystem is held in memory, so files written count against the sandbox
	// memory. Defaults to 80. mk3.1 only. Immutable after creation.
	DiskPercent int64 `json:"diskPercent"`
	// Environment variables injected into the sandbox. Supports Kubernetes EnvVar
	// format with valueFrom references.
	Envs []shared.Env `json:"envs"`
	// Absolute expiration timestamp in ISO 8601 format when the sandbox will be
	// deleted
	Expires string `json:"expires"`
	// Extra arguments for kernel selection. Supported keys: 'iptables', 'nfs' (mk3.0),
	// 'tun', 'android' and 'landlock' (mk3.1). The android variant includes tun and
	// iptables and cannot be combined with nfs. The landlock variant enables the
	// Landlock LSM, includes tun and iptables, and cannot be combined with android or
	// nfs. Android and landlock requests are rejected if routing selects mk3.0.
	// 'kernelExtensions' (mk3.1, android only for now) switches on the selected
	// kernel's loadable modules and kernel tracing (eBPF, kprobes, perf); without it
	// they are disabled, even for root. 'kernelPreview' (mk3.1) selects the preview
	// kernel, the next kernel version offered before it becomes the default; it has
	// the default kernel's features (iptables included), cannot be combined with
	// landlock or nfs, and is rejected if routing selects mk3.0. Together with android
	// it selects the android variant on the preview kernel (tun, iptables and a
	// dedicated egress gateway included); without android it cannot be combined with
	// tun or a dedicated egress gateway. Values: 'enabled' or 'disabled'. Determines
	// which kernel variant the workload runs on. Immutable after creation.
	ExtraArgs map[string]string `json:"extraArgs"`
	// Sandbox image to use. Can be a public Blaxel image (e.g.,
	// blaxel/base-image:latest) or a custom template image built with 'bl deploy'.
	Image string `json:"image"`
	// Memory allocation in megabytes. CPU is allocated from the selected memory
	// allocation and is not charged separately (by default, 8192 MB = 4 CPU cores and
	// 16384 MB = 6 CPU cores).
	Memory int64 `json:"memory"`
	// Set of ports for a resource
	Ports []Port `json:"ports"`
	// Build the image resolved to when the sandbox was created, as the image with its
	// tag replaced by the build tag, followed by the build digest when one is
	// recorded. Set by the platform at creation and kept while the instance runs; a
	// value sent by a client is ignored.
	ResolvedImage string `json:"resolvedImage"`
	// Seconds the sandbox gets after a SIGUSR2 to prepare before it goes to standby
	// (scale to zero). The workload can say it is done earlier by writing to
	// $BLAXEL_STANDBY_READY_FILE. Defaults to 0: no signal, immediate standby.
	StandbyGracePeriodSeconds int64 `json:"standbyGracePeriodSeconds"`
	// Duration in seconds the pod needs to terminate gracefully. Defaults to 0 for
	// immediate termination.
	TerminationGracePeriodSeconds int64 `json:"terminationGracePeriodSeconds"`
	// Max-age from creation: the sandbox is deleted this long after it is created,
	// regardless of activity (not an idle timeout). Units s, m, h, d, w (e.g., '30m',
	// '24h', '7d', '2w'), minimum '5m'. For idle-based cleanup, use a lifecycle
	// expiration policy of type ttl-idle.
	Ttl string `json:"ttl"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DiskPercent                   respjson.Field
		Envs                          respjson.Field
		Expires                       respjson.Field
		ExtraArgs                     respjson.Field
		Image                         respjson.Field
		Memory                        respjson.Field
		Ports                         respjson.Field
		ResolvedImage                 respjson.Field
		StandbyGracePeriodSeconds     respjson.Field
		TerminationGracePeriodSeconds respjson.Field
		Ttl                           respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxRuntime) RawJSON() string { return r.JSON.raw }
func (r *SandboxRuntime) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SandboxRuntime to a SandboxRuntimeParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SandboxRuntimeParam.Overrides()
func (r SandboxRuntime) ToParam() SandboxRuntimeParam {
	return param.Override[SandboxRuntimeParam](json.RawMessage(r.RawJSON()))
}

// Runtime configuration defining how the sandbox VM is provisioned and its
// resource limits
type SandboxRuntimeParam struct {
	// Maximum share of the sandbox memory its filesystem can use, in percent (10-95).
	// The filesystem is held in memory, so files written count against the sandbox
	// memory. Defaults to 80. mk3.1 only. Immutable after creation.
	DiskPercent param.Opt[int64] `json:"diskPercent,omitzero"`
	// Absolute expiration timestamp in ISO 8601 format when the sandbox will be
	// deleted
	Expires param.Opt[string] `json:"expires,omitzero"`
	// Sandbox image to use. Can be a public Blaxel image (e.g.,
	// blaxel/base-image:latest) or a custom template image built with 'bl deploy'.
	Image param.Opt[string] `json:"image,omitzero"`
	// Memory allocation in megabytes. CPU is allocated from the selected memory
	// allocation and is not charged separately (by default, 8192 MB = 4 CPU cores and
	// 16384 MB = 6 CPU cores).
	Memory param.Opt[int64] `json:"memory,omitzero"`
	// Seconds the sandbox gets after a SIGUSR2 to prepare before it goes to standby
	// (scale to zero). The workload can say it is done earlier by writing to
	// $BLAXEL_STANDBY_READY_FILE. Defaults to 0: no signal, immediate standby.
	StandbyGracePeriodSeconds param.Opt[int64] `json:"standbyGracePeriodSeconds,omitzero"`
	// Duration in seconds the pod needs to terminate gracefully. Defaults to 0 for
	// immediate termination.
	TerminationGracePeriodSeconds param.Opt[int64] `json:"terminationGracePeriodSeconds,omitzero"`
	// Max-age from creation: the sandbox is deleted this long after it is created,
	// regardless of activity (not an idle timeout). Units s, m, h, d, w (e.g., '30m',
	// '24h', '7d', '2w'), minimum '5m'. For idle-based cleanup, use a lifecycle
	// expiration policy of type ttl-idle.
	Ttl param.Opt[string] `json:"ttl,omitzero"`
	// Environment variables injected into the sandbox. Supports Kubernetes EnvVar
	// format with valueFrom references.
	Envs []shared.EnvParam `json:"envs,omitzero"`
	// Extra arguments for kernel selection. Supported keys: 'iptables', 'nfs' (mk3.0),
	// 'tun', 'android' and 'landlock' (mk3.1). The android variant includes tun and
	// iptables and cannot be combined with nfs. The landlock variant enables the
	// Landlock LSM, includes tun and iptables, and cannot be combined with android or
	// nfs. Android and landlock requests are rejected if routing selects mk3.0.
	// 'kernelExtensions' (mk3.1, android only for now) switches on the selected
	// kernel's loadable modules and kernel tracing (eBPF, kprobes, perf); without it
	// they are disabled, even for root. 'kernelPreview' (mk3.1) selects the preview
	// kernel, the next kernel version offered before it becomes the default; it has
	// the default kernel's features (iptables included), cannot be combined with
	// landlock or nfs, and is rejected if routing selects mk3.0. Together with android
	// it selects the android variant on the preview kernel (tun, iptables and a
	// dedicated egress gateway included); without android it cannot be combined with
	// tun or a dedicated egress gateway. Values: 'enabled' or 'disabled'. Determines
	// which kernel variant the workload runs on. Immutable after creation.
	ExtraArgs map[string]string `json:"extraArgs,omitzero"`
	// Set of ports for a resource
	Ports []PortParam `json:"ports,omitzero"`
	paramObj
}

func (r SandboxRuntimeParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxRuntimeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxRuntimeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for a sandbox including its image, memory, ports, region, and
// lifecycle policies
type SandboxSpec struct {
	// When false, the sandbox is disabled and will not accept connections
	Enabled bool `json:"enabled"`
	// Lifecycle configuration controlling automatic sandbox deletion based on idle
	// time, max age, or specific dates
	Lifecycle SandboxLifecycle `json:"lifecycle"`
	// Network configuration for a sandbox including subnet, firewall rulesets, domain
	// filtering, egress IP binding, and proxy settings
	Network SandboxNetwork `json:"network"`
	// Region where the sandbox should be created (e.g. us-pdx-1, eu-lon-1). If not
	// specified, defaults to the region closest to the user.
	Region string `json:"region"`
	// Runtime configuration defining how the sandbox VM is provisioned and its
	// resource limits
	Runtime SandboxRuntime     `json:"runtime"`
	Volumes []VolumeAttachment `json:"volumes"`
	// VPC name for the sandbox. Defaults to "default" when absent.
	Vpc string `json:"vpc"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		Lifecycle   respjson.Field
		Network     respjson.Field
		Region      respjson.Field
		Runtime     respjson.Field
		Volumes     respjson.Field
		Vpc         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxSpec) RawJSON() string { return r.JSON.raw }
func (r *SandboxSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SandboxSpec to a SandboxSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SandboxSpecParam.Overrides()
func (r SandboxSpec) ToParam() SandboxSpecParam {
	return param.Override[SandboxSpecParam](json.RawMessage(r.RawJSON()))
}

// Configuration for a sandbox including its image, memory, ports, region, and
// lifecycle policies
type SandboxSpecParam struct {
	// When false, the sandbox is disabled and will not accept connections
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// Region where the sandbox should be created (e.g. us-pdx-1, eu-lon-1). If not
	// specified, defaults to the region closest to the user.
	Region param.Opt[string] `json:"region,omitzero"`
	// VPC name for the sandbox. Defaults to "default" when absent.
	Vpc param.Opt[string] `json:"vpc,omitzero"`
	// Lifecycle configuration controlling automatic sandbox deletion based on idle
	// time, max age, or specific dates
	Lifecycle SandboxLifecycleParam `json:"lifecycle,omitzero"`
	// Network configuration for a sandbox including subnet, firewall rulesets, domain
	// filtering, egress IP binding, and proxy settings
	Network SandboxNetworkParam `json:"network,omitzero"`
	// Runtime configuration defining how the sandbox VM is provisioned and its
	// resource limits
	Runtime SandboxRuntimeParam     `json:"runtime,omitzero"`
	Volumes []VolumeAttachmentParam `json:"volumes,omitzero"`
	paramObj
}

func (r SandboxSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow SandboxSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SandboxSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for attaching a volume to a sandbox at a specific filesystem path.
// Defaults to a persistent volume; set type to "ephemeral" for disk-backed scratch
// space created with the sandbox and destroyed when it stops.
type VolumeAttachment struct {
	// Absolute filesystem path where the volume will be mounted inside the sandbox
	MountPath string `json:"mountPath"`
	// For persistent volumes, the name of the volume resource to attach (must exist in
	// the same workspace and region). For ephemeral volumes, an identifier used to
	// reference the volume internally.
	Name string `json:"name"`
	// If true, the volume is mounted read-only and cannot be modified by the sandbox
	ReadOnly bool `json:"readOnly"`
	// Storage capacity in megabytes. Required for ephemeral volumes, ignored for
	// persistent volumes.
	SizeMB int64 `json:"sizeMb"`
	// Type of volume. Defaults to "persistent" (an existing volume resource). Use
	// "ephemeral" for temporary disk-backed storage created with the sandbox.
	//
	// Any of "persistent", "ephemeral".
	Type VolumeAttachmentType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MountPath   respjson.Field
		Name        respjson.Field
		ReadOnly    respjson.Field
		SizeMB      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VolumeAttachment) RawJSON() string { return r.JSON.raw }
func (r *VolumeAttachment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this VolumeAttachment to a VolumeAttachmentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// VolumeAttachmentParam.Overrides()
func (r VolumeAttachment) ToParam() VolumeAttachmentParam {
	return param.Override[VolumeAttachmentParam](json.RawMessage(r.RawJSON()))
}

// Type of volume. Defaults to "persistent" (an existing volume resource). Use
// "ephemeral" for temporary disk-backed storage created with the sandbox.
type VolumeAttachmentType string

const (
	VolumeAttachmentTypePersistent VolumeAttachmentType = "persistent"
	VolumeAttachmentTypeEphemeral  VolumeAttachmentType = "ephemeral"
)

// Configuration for attaching a volume to a sandbox at a specific filesystem path.
// Defaults to a persistent volume; set type to "ephemeral" for disk-backed scratch
// space created with the sandbox and destroyed when it stops.
type VolumeAttachmentParam struct {
	// Absolute filesystem path where the volume will be mounted inside the sandbox
	MountPath param.Opt[string] `json:"mountPath,omitzero"`
	// For persistent volumes, the name of the volume resource to attach (must exist in
	// the same workspace and region). For ephemeral volumes, an identifier used to
	// reference the volume internally.
	Name param.Opt[string] `json:"name,omitzero"`
	// If true, the volume is mounted read-only and cannot be modified by the sandbox
	ReadOnly param.Opt[bool] `json:"readOnly,omitzero"`
	// Storage capacity in megabytes. Required for ephemeral volumes, ignored for
	// persistent volumes.
	SizeMB param.Opt[int64] `json:"sizeMb,omitzero"`
	// Type of volume. Defaults to "persistent" (an existing volume resource). Use
	// "ephemeral" for temporary disk-backed storage created with the sandbox.
	//
	// Any of "persistent", "ephemeral".
	Type VolumeAttachmentType `json:"type,omitzero"`
	paramObj
}

func (r VolumeAttachmentParam) MarshalJSON() (data []byte, err error) {
	type shadow VolumeAttachmentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeAttachmentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pre-configured sandbox template available in the Sandbox Hub for quick
// deployment with predefined tools and configurations
type SandboxGetHubResponse struct {
	// Categories of the definition
	Categories []map[string]any `json:"categories"`
	// If the definition is coming soon
	ComingSoon bool `json:"coming_soon"`
	// Optional Hub template settings applied by the console without additional sandbox
	// creation lookups.
	CreationOptions SandboxGetHubResponseCreationOptions `json:"creationOptions"`
	// Description of the definition
	Description string `json:"description"`
	// Display name of the definition
	DisplayName string `json:"displayName"`
	// If the definition is enterprise
	Enterprise bool `json:"enterprise"`
	// If the definition is hidden
	Hidden bool `json:"hidden"`
	// Icon of the definition
	Icon string `json:"icon"`
	// Nonempty dark-mode icon URL in responses. Blank inputs use the resolved
	// light-mode icon.
	IconDark string `json:"iconDark"`
	// Nonempty light-mode icon URL in responses. Blank inputs use icon, iconDark, then
	// the default Hub icon.
	IconLight string `json:"iconLight"`
	// Image of the Sandbox definition
	Image string `json:"image"`
	// Long description of the definition
	LongDescription string `json:"longDescription"`
	// Memory of the Sandbox definition in MB
	Memory int64 `json:"memory"`
	// Name of the artifact
	Name string `json:"name"`
	// Set of ports for a resource
	Ports []Port `json:"ports"`
	// Tags of the definition
	Tags string `json:"tags"`
	// URL of the definition
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Categories      respjson.Field
		ComingSoon      respjson.Field
		CreationOptions respjson.Field
		Description     respjson.Field
		DisplayName     respjson.Field
		Enterprise      respjson.Field
		Hidden          respjson.Field
		Icon            respjson.Field
		IconDark        respjson.Field
		IconLight       respjson.Field
		Image           respjson.Field
		LongDescription respjson.Field
		Memory          respjson.Field
		Name            respjson.Field
		Ports           respjson.Field
		Tags            respjson.Field
		URL             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxGetHubResponse) RawJSON() string { return r.JSON.raw }
func (r *SandboxGetHubResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional Hub template settings applied by the console without additional sandbox
// creation lookups.
type SandboxGetHubResponseCreationOptions struct {
	// Kernel selection arguments copied into runtime.extraArgs. At most 8 entries.
	ExtraArgs map[string]string `json:"extraArgs"`
	// Volume attachments included in the creation request. At most 5 attachments per
	// template.
	Volumes []VolumeAttachment `json:"volumes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraArgs   respjson.Field
		Volumes     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxGetHubResponseCreationOptions) RawJSON() string { return r.JSON.raw }
func (r *SandboxGetHubResponseCreationOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SandboxNewParams struct {
	// Lightweight virtual machine for secure AI code execution. Sandboxes resume from
	// standby in under 25ms and automatically scale to zero after inactivity,
	// preserving memory state including running processes and filesystem.
	Sandbox SandboxParam
	// If true, return the existing sandbox instead of a 409 when one with this name is
	// alive. A name held by a FAILED or TERMINATED sandbox is reused, and a deletion
	// or a concurrent creation still in flight is waited for (with backoff) so the
	// response is the sandbox, not a conflict to retry.
	CreateIfNotExist param.Opt[bool] `query:"createIfNotExist,omitzero" json:"-"`
	paramObj
}

func (r SandboxNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Sandbox)
}
func (r *SandboxNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [SandboxNewParams]'s query parameters as `url.Values`.
func (r SandboxNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SandboxUpdateParams struct {
	// Lightweight virtual machine for secure AI code execution. Sandboxes resume from
	// standby in under 25ms and automatically scale to zero after inactivity,
	// preserving memory state including running processes and filesystem.
	Sandbox SandboxParam
	paramObj
}

func (r SandboxUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Sandbox)
}
func (r *SandboxUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SandboxListParams struct {
	// Opaque cursor returned by a previous response's meta.nextCursor. Only valid for
	// the same query (workspace + filters); the server rejects cursors bound to a
	// different query or older than 24h. Omit on the first page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Filter sandboxes by external ID. When set, only sandboxes matching this
	// caller-owned identifier are returned.
	ExternalID param.Opt[string] `query:"externalId,omitzero" json:"-"`
	// Maximum number of items to return per page. Defaults to 50, clamped to 200.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Substring search across `metadata.name`, `metadata.displayName` and labels
	// (keys + values). Trimmed and lowercased server-side; queries shorter than 2
	// characters fall back to the unfiltered listing. Bound into the cursor
	// fingerprint so a cursor opened with one query cannot be reused with another.
	// Only honoured starting on Blaxel-Version 2026-04-28.
	Q param.Opt[string] `query:"q,omitzero" json:"-"`
	// If true, include terminated sandboxes in the response. Defaults to false.
	ShowTerminated param.Opt[bool] `query:"showTerminated,omitzero" json:"-"`
	// Comma-separated list of statuses to filter on (e.g. `DEPLOYED,FAILED`). When set
	// it takes precedence over `showTerminated`. Unknown values are rejected with
	// a 400. Bound into the cursor fingerprint.
	Status param.Opt[string] `query:"status,omitzero" json:"-"`
	// Start from a known pagination boundary. `end` is only supported for `createdAt`
	// listings (asc or desc) and returns the tail page directly without walking every
	// cursor from the first page.
	//
	// Any of "end".
	Anchor SandboxListParamsAnchor `query:"anchor,omitzero" json:"-"`
	// Sort spec, formatted as `<key>:<direction>`. Allowed values are `createdAt:desc`
	// (default), `createdAt:asc`, `name:asc`, `name:desc`. The cursor fingerprint is
	// bound to the sort, so a cursor opened with one value cannot be reused with
	// another. Only honoured starting on Blaxel-Version 2026-04-28.
	//
	// Any of "createdAt:desc", "createdAt:asc", "name:asc", "name:desc".
	Sort SandboxListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SandboxListParams]'s query parameters as `url.Values`.
func (r SandboxListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Start from a known pagination boundary. `end` is only supported for `createdAt`
// listings (asc or desc) and returns the tail page directly without walking every
// cursor from the first page.
type SandboxListParamsAnchor string

const (
	SandboxListParamsAnchorEnd SandboxListParamsAnchor = "end"
)

// Sort spec, formatted as `<key>:<direction>`. Allowed values are `createdAt:desc`
// (default), `createdAt:asc`, `name:asc`, `name:desc`. The cursor fingerprint is
// bound to the sort, so a cursor opened with one value cannot be reused with
// another. Only honoured starting on Blaxel-Version 2026-04-28.
type SandboxListParamsSort string

const (
	SandboxListParamsSortCreatedAtDesc SandboxListParamsSort = "createdAt:desc"
	SandboxListParamsSortCreatedAtAsc  SandboxListParamsSort = "createdAt:asc"
	SandboxListParamsSortNameAsc       SandboxListParamsSort = "name:asc"
	SandboxListParamsSortNameDesc      SandboxListParamsSort = "name:desc"
)
