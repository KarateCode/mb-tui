package wwwinc_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCopyFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	copyFilesCmd := fmt.Sprintf(
		`cd /client/%s/archive; cp %s.* %s; cd %s; ls %s.*`,
		t.Env.SubFolder,
		batchChoice,
		dumpDir,
		dumpDir,
		batchChoice,
	)

	return copyFilesCmd
}
