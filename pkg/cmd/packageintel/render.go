package packageintel

import (
	"encoding/json"

	"github.com/spf13/cobra"
	"github.com/vulncheck-oss/cli/internal/output"
)

// emitData writes body's data, as the server sent it.
func emitData(cmd *cobra.Command, body json.RawMessage) error {
	data, err := rawData(body)
	if err != nil {
		return err
	}
	return output.FromCmd(cmd).JSON(data)
}
