package vida_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCleanServerFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	return fmt.Sprintf(
		"cd %s; rm %s_*",
		dumpDir,
		batchChoice,
	)
}
