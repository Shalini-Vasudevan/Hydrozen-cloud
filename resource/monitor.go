package resource

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const hydrozenAPIBase = "https://api.hydrozen.io/v1"

/* =========================
   RESOURCE STRUCT
========================= */

type MonitorResource struct {
	apiKey string
}

func NewMonitorResource() resource.Resource {
	return &MonitorResource{}
}

/* =========================
   RESOURCE MODEL
========================= */

type MonitorModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	Url      types.String `tfsdk:"url"`
	Interval types.Int64  `tfsdk:"interval"`
	Enabled  types.Bool  `tfsdk:"enabled"`
}

/* =========================
   METADATA
========================= */

func (r *MonitorResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

/* =========================
   SCHEMA
========================= */

func (r *MonitorResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"name": schema.StringAttribute{Required: true},
			"type": schema.StringAttribute{Required: true},
			"url": schema.StringAttribute{Optional: true},
			"interval": schema.Int64Attribute{Required: true},
			"enabled": schema.BoolAttribute{Computed: true},
		},
	}
}

/* =========================
   CONFIGURE (IMPORTANT)
========================= */

func (r *MonitorResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}
	r.apiKey = req.ProviderData.(string)
}

/* =========================
   CREATE
========================= */

func (r *MonitorResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var plan MonitorModel
	req.Plan.Get(ctx, &plan)

	payload := map[string]interface{}{
		"name":     plan.Name.ValueString(),
		"type":     plan.Type.ValueString(),
		"url":      plan.Url.ValueString(),
		"interval": plan.Interval.ValueInt64(),
	}

	body, _ := json.Marshal(payload)

	httpReq, err := http.NewRequest(
		"POST",
		hydrozenAPIBase+"/monitors",
		bytes.NewBuffer(body),
	)
	if err != nil {
		resp.Diagnostics.AddError("HTTP Error", err.Error())
		return
	}

	httpReq.Header.Set("Authorization", r.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	defer res.Body.Close()

	if res.StatusCode != 201 {
		resp.Diagnostics.AddError(
			"API Error",
			fmt.Sprintf("Unexpected status code: %d", res.StatusCode),
		)
		return
	}

	var apiResp struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}

	json.NewDecoder(res.Body).Decode(&apiResp)

	plan.ID = types.StringValue(apiResp.ID)
	plan.Enabled = types.BoolValue(apiResp.Enabled)

	resp.State.Set(ctx, &plan)
}

/* =========================
   READ
========================= */

func (r *MonitorResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state MonitorModel
	req.State.Get(ctx, &state)

	httpReq, _ := http.NewRequest(
		"GET",
		hydrozenAPIBase+"/monitors/"+state.ID.ValueString(),
		nil,
	)
	httpReq.Header.Set("Authorization", r.apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil || res.StatusCode == 404 {
		resp.State.RemoveResource(ctx)
		return
	}
	defer res.Body.Close()

	var apiResp struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Url      string `json:"url"`
		Interval int64  `json:"interval"`
		Enabled  bool   `json:"enabled"`
	}

	json.NewDecoder(res.Body).Decode(&apiResp)

	state.Name = types.StringValue(apiResp.Name)
	state.Type = types.StringValue(apiResp.Type)
	state.Url = types.StringValue(apiResp.Url)
	state.Interval = types.Int64Value(apiResp.Interval)
	state.Enabled = types.BoolValue(apiResp.Enabled)

	resp.State.Set(ctx, &state)
}

/* =========================
   UPDATE (REQUIRED)
========================= */

func (r *MonitorResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan MonitorModel
	req.Plan.Get(ctx, &plan)
	resp.State.Set(ctx, &plan)
}

/* =========================
   DELETE
========================= */

func (r *MonitorResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var state MonitorModel
	req.State.Get(ctx, &state)

	httpReq, _ := http.NewRequest(
		"DELETE",
		hydrozenAPIBase+"/monitors/"+state.ID.ValueString(),
		nil,
	)
	httpReq.Header.Set("Authorization", r.apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	client.Do(httpReq)

	resp.State.RemoveResource(ctx)
}
