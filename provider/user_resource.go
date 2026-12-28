package provider

import (
	"context"

	"github.com/Sovforge/terraform-provider-scutum/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &UserResource{}

type UserResource struct{ client *client.Client }

func NewUserResource() resource.Resource { return &UserResource{} }

type userModel struct {
	ID       types.String `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	Roles    types.List   `tfsdk:"roles"`
}

func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage a Scutum user account and role assignment.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"username": schema.StringAttribute{Required: true},
			"password": schema.StringAttribute{Required: true, Sensitive: true, Description: "Password (at least 8 characters). Changing it sets the new password."},
			"roles": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Role names to assign to this user (e.g. \"admin\", \"developer\").",
			},
		},
	}
}

func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", "Expected *client.Client")
		return
	}
	r.client = c
}

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var roles []string
	if !m.Roles.IsNull() {
		resp.Diagnostics.Append(m.Roles.ElementsAs(ctx, &roles, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	u, err := r.client.CreateUser(ctx, client.User{
		Username: m.Username.ValueString(),
		Password: m.Password.ValueString(),
		Roles:    roles,
	})
	if err != nil {
		resp.Diagnostics.AddError("Create user failed", err.Error())
		return
	}
	m.ID = types.StringValue(u.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	u, err := r.client.GetUser(ctx, m.ID.ValueString())
	if err != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.Username = types.StringValue(u.Username)
	if u.Roles != nil {
		list, diag := types.ListValueFrom(ctx, types.StringType, u.Roles)
		resp.Diagnostics.Append(diag...)
		m.Roles = list
	}
	// Password is write-only / not returned by the API; preserve state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, prior userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var roles []string
	if !m.Roles.IsNull() {
		resp.Diagnostics.Append(m.Roles.ElementsAs(ctx, &roles, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	update := client.User{Username: m.Username.ValueString(), Roles: roles}
	if m.Password.ValueString() != prior.Password.ValueString() {
		update.Password = m.Password.ValueString()
	}
	// Scutum answers 204 without a body: the planned values are the result.
	if _, err := r.client.UpdateUser(ctx, m.ID.ValueString(), update); err != nil {
		resp.Diagnostics.AddError("Update user failed", err.Error())
		return
	}
	m.ID = prior.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteUser(ctx, m.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete user failed", err.Error())
	}
}
