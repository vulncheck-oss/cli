package packageintel

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	pkgintel "github.com/vulncheck-oss/cli/pkg/sdk/packageintel"
)

// status is GET /status. A product that is down answers with the same body,
// so it prints, and warns, rather than failing.
func status(connect connector) *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Short:   i18n.C.PackageIntelStatusShort,
		Example: "  $ vulncheck package-intel status",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			response, err := pkgintel.New(connect(ctx)).GetStatus(ctx)
			if err != nil {
				return withHint(err)
			}
			r := output.FromCmd(cmd)
			if s := response.Data; s.Status != pkgintel.ProductHealthOK {
				r.Warn(i18n.C.PackageIntelStatusNotOK, s.Status, strings.Join(s.DegradedBy, ", "))
			}
			return emitData(cmd, response.Raw)
		},
	}
}

// openAPI is GET /openapi.json.
func openAPI(connect connector) *cobra.Command {
	return &cobra.Command{
		Use:     "openapi",
		Short:   i18n.C.PackageIntelOpenAPIShort,
		Example: "  $ vulncheck package-intel openapi > package-intel.json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			doc, err := pkgintel.New(connect(ctx)).GetOpenAPI(ctx)
			if err != nil {
				return withHint(err)
			}
			return output.FromCmd(cmd).JSON(doc)
		},
	}
}
