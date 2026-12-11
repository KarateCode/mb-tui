package peak_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCleanServerFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	prefix := calcPrefix(t.ClientCode())

	cmd := fmt.Sprintf(
		"cd %s; rm %s*%s.*",
		dumpDir,
		prefix,
		batchChoice,
	)

	return cmd
}
