package provider

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ferriskey/terraform-provider-ferriskey/internal/client"
)

var (
	_ resource.Resource                = &portalThemeTokensResource{}
	_ resource.ResourceWithConfigure   = &portalThemeTokensResource{}
	_ resource.ResourceWithImportState = &portalThemeTokensResource{}
)

func NewPortalThemeTokensResource() resource.Resource {
	return &portalThemeTokensResource{}
}

type portalThemeTokensResource struct {
	client *client.Client
}

type portalThemeTokensResourceModel struct {
	ID     types.String `tfsdk:"id"`
	Realm  types.String `tfsdk:"realm"`
	Config types.String `tfsdk:"config"`
}

func (r *portalThemeTokensResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_portal_theme_tokens"
}

func (r *portalThemeTokensResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Sets the design tokens of a realm's active portal theme (singleton per realm) and leaves " +
			"its pages alone, so the login pages keep FerrisKey's built-in layout in the realm's colours. When the " +
			"realm has no active theme, the server creates one named `Default` with empty pages and activates it. " +
			"Do not combine with a `ferriskey_portal_theme` whose `config` targets the same active theme: both would " +
			"write its tokens. Destroying this resource resets the active theme's tokens to the server defaults.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Resource identifier (equal to `realm`).",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"realm": schema.StringAttribute{
				MarkdownDescription: "Realm whose active theme tokens are managed. Changing this forces a new resource.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"config": schema.StringAttribute{
				MarkdownDescription: "Design tokens (`colors`, `darkColors`, `fonts`, `borders`, `spacing`) as a JSON " +
					"string, typically built with `jsonencode`. Omitted keys take server defaults; the server's " +
					"defaults are not treated as drift as long as every configured key matches. The API replaces the " +
					"whole config on every update.",
				Required:   true,
				Validators: []validator.String{portalJSONValidator{}},
			},
		},
	}
}

func (r *portalThemeTokensResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	c, errMsg := providerClient(req.ProviderData)
	if errMsg != "" {
		resp.Diagnostics.AddError("Unexpected provider data type", errMsg)
		return
	}
	r.client = c
}

func (r *portalThemeTokensResource) put(ctx context.Context, plan *portalThemeTokensResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	realm := plan.Realm.ValueString()
	theme, err := r.client.PutPortalThemeTokens(ctx, realm, json.RawMessage(plan.Config.ValueString()))
	if err != nil {
		diags.AddError("Error setting portal theme tokens", err.Error())
		return diags
	}
	return r.flatten(realm, theme.Config, plan)
}

func (r *portalThemeTokensResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan portalThemeTokensResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.put(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *portalThemeTokensResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state portalThemeTokensResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	realm := state.Realm.ValueString()
	cfg, err := r.client.GetPortalThemeTokens(ctx, realm)
	if err != nil {
		if errors.Is(err, client.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading portal theme tokens", err.Error())
		return
	}

	resp.Diagnostics.Append(r.flatten(realm, cfg, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *portalThemeTokensResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan portalThemeTokensResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.put(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *portalThemeTokensResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state portalThemeTokensResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.PutPortalThemeTokens(ctx, state.Realm.ValueString(), json.RawMessage(`{}`))
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Error resetting portal theme tokens", err.Error())
	}
}

func (r *portalThemeTokensResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("realm"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *portalThemeTokensResource) flatten(realm string, server json.RawMessage, m *portalThemeTokensResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	m.ID = types.StringValue(realm)
	m.Realm = types.StringValue(realm)

	cfg, err := portalReconcileJSON(m.Config, server, true)
	if err != nil {
		diags.AddError("Invalid portal theme tokens returned by the API", err.Error())
		return diags
	}
	m.Config = cfg
	return diags
}
