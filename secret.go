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
// new version.
func (r *SecretService) New(ctx context.Context, body SecretNewParams, opts ...option.RequestOption) (res *Secret, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "secrets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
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
	// Optional restriction on where the secret may be sent, at most 50 entries, same
	// syntax as routing destinations: a host, optionally followed by a path glob. With
	// entries, the proxy substitutes the secret only toward these destinations. With
	// an empty list, the secret is not restricted to a destination: it is substituted
	// wherever a routing rule references it, and the destinations of that rule still
	// apply. On an upsert there are three cases. The secret does not exist yet:
	// leaving the field out is the same as an empty list. The secret exists and the
	// field is left out: its destinations are kept unchanged, so sending a new value
	// alone never changes where the secret may be sent. The secret exists and the
	// field is present: the list replaces the stored one, and an empty list removes
	// the restriction. A response always carries the list, empty when there is no
	// restriction.
	Destinations []string `json:"destinations"`
	// Encryption context your key requires to decrypt the value, for a secret
	// encrypted with your own key, whatever the provider of the key. At most 16 pairs.
	// A value is a fixed string or one request attribute, resolved when the secret is
	// used: {{request.host}}, {{request.method}}, {{workspace}}, {{account}} or
	// {{sandbox}}. Not accepted with the "default" secret manager.
	EncryptionContext map[string]string `json:"encryptionContext"`
	// Free-text note for the people who manage the secret: how to rotate it, who owns
	// it, where the value comes from. Never put the secret value or any credential
	// here: unlike the value, the note is stored readable and returned by the API. At
	// most 2000 characters. On an upsert, leaving the field out keeps the stored note;
	// an empty string removes it. The note of a secret that exists can be changed
	// alone, without sending the value: an upsert with only name and note changes the
	// note and nothing else. It stores no new version of the value and leaves
	// updatedAt as it is.
	Note string `json:"note"`
	// Secret manager that encrypts the secret: "default" or the name of a secret
	// manager of the workspace. With "default" the value is the plaintext, which is
	// encrypted before it is stored. With any other secret manager the value is the
	// ciphertext produced with your own key, in the form its provider returns (base64
	// for aws-kms, vault:v1:... for hashicorp-vault): it is stored as is and can never
	// be read here.
	SecretManager string `json:"secretManager"`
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
	// alone, without value, secretManager, encryptionContext or destinations.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name              respjson.Field
		CreatedAt         respjson.Field
		Destinations      respjson.Field
		EncryptionContext respjson.Field
		Note              respjson.Field
		SecretManager     respjson.Field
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
	// Free-text note for the people who manage the secret: how to rotate it, who owns
	// it, where the value comes from. Never put the secret value or any credential
	// here: unlike the value, the note is stored readable and returned by the API. At
	// most 2000 characters. On an upsert, leaving the field out keeps the stored note;
	// an empty string removes it. The note of a secret that exists can be changed
	// alone, without sending the value: an upsert with only name and note changes the
	// note and nothing else. It stores no new version of the value and leaves
	// updatedAt as it is.
	Note param.Opt[string] `json:"note,omitzero"`
	// Secret manager that encrypts the secret: "default" or the name of a secret
	// manager of the workspace. With "default" the value is the plaintext, which is
	// encrypted before it is stored. With any other secret manager the value is the
	// ciphertext produced with your own key, in the form its provider returns (base64
	// for aws-kms, vault:v1:... for hashicorp-vault): it is stored as is and can never
	// be read here.
	SecretManager param.Opt[string] `json:"secretManager,omitzero"`
	// Secret value. Write-only, never returned by the API. Required on every upsert
	// except one: to change only the note of a secret that exists, send name and note
	// alone, without value, secretManager, encryptionContext or destinations.
	Value param.Opt[string] `json:"value,omitzero"`
	// Optional restriction on where the secret may be sent, at most 50 entries, same
	// syntax as routing destinations: a host, optionally followed by a path glob. With
	// entries, the proxy substitutes the secret only toward these destinations. With
	// an empty list, the secret is not restricted to a destination: it is substituted
	// wherever a routing rule references it, and the destinations of that rule still
	// apply. On an upsert there are three cases. The secret does not exist yet:
	// leaving the field out is the same as an empty list. The secret exists and the
	// field is left out: its destinations are kept unchanged, so sending a new value
	// alone never changes where the secret may be sent. The secret exists and the
	// field is present: the list replaces the stored one, and an empty list removes
	// the restriction. A response always carries the list, empty when there is no
	// restriction.
	Destinations []string `json:"destinations,omitzero"`
	// Encryption context your key requires to decrypt the value, for a secret
	// encrypted with your own key, whatever the provider of the key. At most 16 pairs.
	// A value is a fixed string or one request attribute, resolved when the secret is
	// used: {{request.host}}, {{request.method}}, {{workspace}}, {{account}} or
	// {{sandbox}}. Not accepted with the "default" secret manager.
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
	paramObj
}

func (r SecretNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Secret)
}
func (r *SecretNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
