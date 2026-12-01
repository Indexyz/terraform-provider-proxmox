// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestStorageContentsDataSourceProjectsAndValidates(t *testing.T) {
	ctx := context.Background()
	ds := NewStorageContentsDataSource()

	var metaResp datasource.MetadataResponse
	ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "proxmox"}, &metaResp)
	if metaResp.TypeName != "proxmox_storage_contents" {
		t.Fatalf("unexpected type name: %q", metaResp.TypeName)
	}

	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	validator, ok := ds.(datasource.DataSourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement DataSourceWithValidateConfig", ds)
	}
	var badValidate datasource.ValidateConfigResponse
	validator.ValidateConfig(ctx, datasource.ValidateConfigRequest{
		Config: testDataSourceConfig(t, schemaResp, map[string]any{
			"node":    "-bad_node",
			"storage": "local",
		}),
	}, &badValidate)
	if !badValidate.Diagnostics.HasError() {
		t.Fatalf("expected invalid node name diagnostic")
	}

	handler := &lifecycleHandler{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !handler.auth(w, r) {
			return
		}
		switch r.URL.RequestURI() {
		case "/api2/json/nodes/pve-1/storage/local/content?content=iso":
			handler.envelope(w, []map[string]any{
				{"volid": "local:iso/b.iso", "format": "iso", "size": 10, "ctime": 20, "protected": 1},
				{"volid": "local:iso/a.iso", "format": "iso", "size": 5, "notes": "seed"},
			})
		default:
			handler.fail(w, "unexpected request: %s %s", r.Method, r.URL.RequestURI())
		}
	}))
	defer server.Close()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement DataSourceWithConfigure", ds)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: testLifecycleClient(t, server)}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure diagnostics: %v", configureResp.Diagnostics)
	}

	readResp := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	ds.Read(ctx, datasource.ReadRequest{
		Config: testDataSourceConfig(t, schemaResp, map[string]any{
			"node":    "pve-1",
			"storage": "local",
			"content": "iso",
		}),
	}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}
	var state storageContentsModel
	if diags := readResp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if len(state.Volumes) != 2 || state.Volumes[0].VolID.ValueString() != "local:iso/a.iso" || state.Volumes[0].Content.ValueString() != "iso" {
		t.Fatalf("unexpected projection: %#v", state.Volumes)
	}
	if state.ID.ValueString() != "pve-1/local/iso" || state.Volumes[1].Size.ValueInt64() != 10 || !state.Volumes[1].Protected.ValueBool() {
		t.Fatalf("unexpected metadata: %#v", state)
	}
	handler.assert(t)

	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprint(w, `{"message":"missing Datastore.Audit"}`)
	}))
	defer errServer.Close()

	errDS := NewStorageContentsDataSource()
	configurableErr, ok := errDS.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement DataSourceWithConfigure", errDS)
	}
	configurableErr.Configure(ctx, datasource.ConfigureRequest{ProviderData: testLifecycleClient(t, errServer)}, &configureResp)
	errReadResp := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	errDS.Read(ctx, datasource.ReadRequest{
		Config: testDataSourceConfig(t, schemaResp, map[string]any{
			"node":    "pve-1",
			"storage": "local",
		}),
	}, &errReadResp)
	if !errReadResp.Diagnostics.HasError() || !containsDiagnostic(errReadResp.Diagnostics, "missing Datastore.Audit") {
		t.Fatalf("expected preserved API error diagnostics, got %v", errReadResp.Diagnostics)
	}
}
