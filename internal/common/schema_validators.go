package common

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/lxc/incus/v7/shared/osarch"
)

type ArchitectureValidator struct{}

func (v ArchitectureValidator) Description(ctx context.Context) string {
	supportedArchitecturesList := strings.Join(osarch.SupportedArchitectures(), ", ")
	return fmt.Sprintf("Attribute architecture value must be one of: %s.", supportedArchitecturesList)
}

func (v ArchitectureValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ArchitectureValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	value := req.ConfigValue.ValueString()
	if value == "" {
		return
	}

	for _, supportedArchitecture := range osarch.SupportedArchitectures() {
		if value == supportedArchitecture {
			return
		}
	}

	resp.Diagnostics.AddAttributeError(req.Path, "Invalid architecture",
		v.Description(ctx),
	)
}

// Base64Validator ensures the value is valid standard base64.
type Base64Validator struct{}

func (v Base64Validator) Description(ctx context.Context) string {
	return "Value must be valid base64."
}

func (v Base64Validator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v Base64Validator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	_, err := base64.StdEncoding.DecodeString(req.ConfigValue.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid base64 value", err.Error())
	}
}
