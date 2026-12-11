package vida_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCopyFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	return fmt.Sprintf(
		`cd %s; cp %s_*.csv %s 2>/dev/null; cp %s_DONE %s 2>/dev/null; cd %s; ls %s_*`,
		archiveDir(t),
		batchChoice,
		dumpDir,
		batchChoice,
		dumpDir,
		dumpDir,
		batchChoice,
	)
}
