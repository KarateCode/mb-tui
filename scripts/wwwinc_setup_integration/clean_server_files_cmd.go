package wwwinc_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCleanServerFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	cmd := fmt.Sprintf(
		"cd %s; rm %s.*",
		dumpDir,
		batchChoice,
	)

	return cmd
}
