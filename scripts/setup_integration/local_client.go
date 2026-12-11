package setup_integration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

const localMongoHost = "mongodb://127.0.0.1:27017"

var validDatabaseName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// localDatabaseName reads $DATABASE_NAME, the local Mongo database to update.
func localDatabaseName() (string, error) {
	name := os.Getenv("DATABASE_NAME")
	if name == "" {
		return "", fmt.Errorf("$DATABASE_NAME is not set. Set it to your local Mongo database name and try again.")
	}
	if !validDatabaseName.MatchString(name) {
		return "", fmt.Errorf("$DATABASE_NAME %q is not a valid database name.", name)
	}
	return name, nil
}

// updateLocalClient points the local Client record at srcPath and turns off
// integrationMoveFiles, so the job reads the downloaded files in place.
// It only ever connects to the local Mongo instance.
func updateLocalClient(databaseName, clientCode, srcPath string) error {
	code, _ := json.Marshal(clientCode)
	path, _ := json.Marshal(srcPath)
	script := fmt.Sprintf(
		`const r = db.Client.updateOne({code: %s}, {$set: {"config.integrationSrcPath": %s, "config.integrationMoveFiles": false}}); print(r.matchedCount)`,
		code,
		path,
	)

	cmd := exec.Command("mongosh", "--quiet", localMongoHost+"/"+databaseName, "--eval", script)
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return fmt.Errorf("mongosh failed: %v %s", err, output)
	}

	lines := strings.Split(output, "\n")
	if strings.TrimSpace(lines[len(lines)-1]) != "1" {
		return fmt.Errorf("no Client with code %s found in local database %s", clientCode, databaseName)
	}
	return nil
}
