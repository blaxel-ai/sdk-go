// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package blaxel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/blaxel-ai/sdk-go/internal/apijson"
	shimjson "github.com/blaxel-ai/sdk-go/internal/encoding/json"
	"github.com/blaxel-ai/sdk-go/internal/requestconfig"
	"github.com/blaxel-ai/sdk-go/option"
	"github.com/blaxel-ai/sdk-go/packages/param"
	"github.com/blaxel-ai/sdk-go/packages/respjson"
)

// SecretService contains methods and other services that help with interacting
// with the blaxel API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSecretService] method instead.
type SecretService struct {
	Options []option.RequestOption
}

// NewSecretService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSecretService(opts ...option.RequestOption) (r SecretService) {
	r = SecretService{}
	r.Options = opts
	return
}

// Creates or updates a secret by name. Each call that carries a value stores a new
// immutable version; the latest version is the one resolved by the proxy. A call
// with only name and note changes the note of a secret that exists and stores no
// new version. With If-None-Match set to \*, the call only creates and is refused
// with 409 when the secret already exists.
func (r *SecretService) New(ctx context.Context, params SecretNewParams, opts ...option.RequestOption) (res *Secret, err error) {
	if !param.IsOmitted(params.IfNoneMatch) {
		opts = append(opts, option.WithHeader("If-None-Match", fmt.Sprintf("%v", params.IfNoneMatch)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "secrets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Lists the secrets of the workspace. Values are write-only and never returned.
func (r *SecretService) List(ctx context.Context, opts ...option.RequestOption) (res *[]Secret, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "secrets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Deletes a secret and all its versions from the workspace.
func (r *SecretService) Delete(ctx context.Context, secretName string, opts ...option.RequestOption) (res *Secret, err error) {
	opts = slices.Concat(r.Options, opts)
	if secretName == "" {
		err = errors.New("missing required secretName parameter")
		return nil, err
	}
	path := fmt.Sprintf("secrets/%s", secretName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Workspace secret: a named value the platform keeps for the workspace. Values are
// write-only and can never be read back. Every upsert that carries a value stores
// a new immutable version and the latest one is resolved at runtime. One use is
// proxy routing, where a rule references the secret as {{SECRET:name}}. A secret
// can be restricted to destinations; with none it can be used toward any
// destination.
type Secret struct {
	// Case-sensitive secret name
	Name string `json:"name" api:"required"`
	// The date and time when the secret was first created
	CreatedAt string `json:"createdAt"`
	// Destinations the secret resolves for, same syntax as routing destinations: a
	// host, optionally followed by a path glob. The secret is never substituted toward
	// any other destination. A new secret without destinations goes to ["*"], every
	// host. An update without destinations keeps the current ones.
	Destinations []string `json:"destinations"`
	// Encryption context the value was encrypted with, only with a KMS you registered.
	// Your key decrypts only with the same context. A value is a fixed string or
	// exactly one of {{request.host}}, {{request.method}}, {{workspace.id}},
	// {{workspace.name}}, {{sandbox}}, {{account}}, which the proxy fills in for each
	// request. {{account}} is filled in only by a proxy deployed for your workspace.
	// Write-only.
	EncryptionContext map[string]string `json:"encryptionContext"`
	// KMS whose key encrypts the value. "default" (Blaxel's key) takes the value in
	// clear. A KMS you registered takes the base64 ciphertext your key returned, which
	// Blaxel stores and never reads. A new secret without one uses "default"; an
	// update without one keeps the current one.
	Kms string `json:"kms"`
	// Free-text note for the people who manage the secret: how to rotate it, who owns
	// it, where the value comes from. Never put the secret value or any credential
	// here: unlike the value, the note is stored readable and returned by the API. At
	// most 2000 characters. On an upsert, leaving the field out keeps the stored note;
	// an empty string removes it. The note of a secret that exists can be changed
	// alone, without sending the value: an upsert with only name and note changes the
	// note and nothing else. It stores no new version of the value and leaves
	// updatedAt as it is.
	Note string `json:"note"`
	// Delivery of the latest change to every region. Absent once every region applied
	// it; PENDING while a region has not yet; DEGRADED when a region has been behind
	// for more than 15 minutes; DELETING for a deleted secret not yet removed from
	// every region.
	//
	// Any of "PENDING", "DEGRADED", "DELETING".
	Status SecretStatus `json:"status"`
	// The date and time of the latest version
	UpdatedAt string `json:"updatedAt"`
	// Secret value. Write-only, never returned by the API. Required on every upsert
	// except one: to change only the note of a secret that exists, send name and note
	// alone, without value or destinations.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name              respjson.Field
		CreatedAt         respjson.Field
		Destinations      respjson.Field
		EncryptionContext respjson.Field
		Kms               respjson.Field
		Note              respjson.Field
		Status            respjson.Field
		UpdatedAt         respjson.Field
		Value             respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Secret) RawJSON() string { return r.JSON.raw }
func (r *Secret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Secret to a SecretParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SecretParam.Overrides()
func (r Secret) ToParam() SecretParam {
	return param.Override[SecretParam](json.RawMessage(r.RawJSON()))
}

// Delivery of the latest change to every region. Absent once every region applied
// it; PENDING while a region has not yet; DEGRADED when a region has been behind
// for more than 15 minutes; DELETING for a deleted secret not yet removed from
// every region.
type SecretStatus string

const (
	SecretStatusPending  SecretStatus = "PENDING"
	SecretStatusDegraded SecretStatus = "DEGRADED"
	SecretStatusDeleting SecretStatus = "DELETING"
)

// Workspace secret: a named value the platform keeps for the workspace. Values are
// write-only and can never be read back. Every upsert that carries a value stores
// a new immutable version and the latest one is resolved at runtime. One use is
// proxy routing, where a rule references the secret as {{SECRET:name}}. A secret
// can be restricted to destinations; with none it can be used toward any
// destination.
//
// The property Name is required.
type SecretParam struct {
	// Case-sensitive secret name
	Name string `json:"name" api:"required"`
	// KMS whose key encrypts the value. "default" (Blaxel's key) takes the value in
	// clear. A KMS you registered takes the base64 ciphertext your key returned, which
	// Blaxel stores and never reads. A new secret without one uses "default"; an
	// update without one keeps the current one.
	Kms param.Opt[string] `json:"kms,omitzero"`
	// Free-text note for the people who manage the secret: how to rotate it, who owns
	// it, where the value comes from. Never put the secret value or any credential
	// here: unlike the value, the note is stored readable and returned by the API. At
	// most 2000 characters. On an upsert, leaving the field out keeps the stored note;
	// an empty string removes it. The note of a secret that exists can be changed
	// alone, without sending the value: an upsert with only name and note changes the
	// note and nothing else. It stores no new version of the value and leaves
	// updatedAt as it is.
	Note param.Opt[string] `json:"note,omitzero"`
	// Secret value. Write-only, never returned by the API. Required on every upsert
	// except one: to change only the note of a secret that exists, send name and note
	// alone, without value or destinations.
	Value param.Opt[string] `json:"value,omitzero"`
	// Destinations the secret resolves for, same syntax as routing destinations: a
	// host, optionally followed by a path glob. The secret is never substituted toward
	// any other destination. A new secret without destinations goes to ["*"], every
	// host. An update without destinations keeps the current ones.
	Destinations []string `json:"destinations,omitzero"`
	// Encryption context the value was encrypted with, only with a KMS you registered.
	// Your key decrypts only with the same context. A value is a fixed string or
	// exactly one of {{request.host}}, {{request.method}}, {{workspace.id}},
	// {{workspace.name}}, {{sandbox}}, {{account}}, which the proxy fills in for each
	// request. {{account}} is filled in only by a proxy deployed for your workspace.
	// Write-only.
	EncryptionContext map[string]string `json:"encryptionContext,omitzero"`
	paramObj
}

func (r SecretParam) MarshalJSON() (data []byte, err error) {
	type shadow SecretParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SecretParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SecretNewParams struct {
	// Workspace secret: a named value the platform keeps for the workspace. Values are
	// write-only and can never be read back. Every upsert that carries a value stores
	// a new immutable version and the latest one is resolved at runtime. One use is
	// proxy routing, where a rule references the secret as {{SECRET:name}}. A secret
	// can be restricted to destinations; with none it can be used toward any
	// destination.
	Secret SecretParam
	// Any of "\*".
	IfNoneMatch SecretNewParamsIfNoneMatch `header:"If-None-Match,omitzero" json:"-"`
	paramObj
}

func (r SecretNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Secret)
}
func (r *SecretNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SecretNewParamsIfNoneMatch string

const (
	SecretNewParamsIfNoneMatchStar SecretNewParamsIfNoneMatch = "*"
)
