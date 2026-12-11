package peak_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func generateCopyFilesCmd(t setup.Target, batchChoice string, dumpDir string) string {
	prefix := calcPrefix(t.ClientCode())

	copyFilesCmd := fmt.Sprintf(
		`cd /client/%s/archive; cp %s*%s.* %s; cd %s; ls %s*%s.*`,
		t.Env.SubFolder,
		prefix,
		batchChoice,
		dumpDir,
		dumpDir,
		prefix,
		batchChoice,
	)

	return copyFilesCmd
}
