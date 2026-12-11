package setup_integration

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	tui "example.com/downloader/tui"
	downloader "example.com/downloader/tui/downloader"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type step int

const (
	stepEnvMenu step = iota
	stepDetectDumpDir
	stepRegionMenu
	stepIntegrationMenu
	stepCalcBatches
	stepBatchMenu
	stepCopyingBatchFiles
	stepDownloading
	stepCleanServerFiles
	stepConfirmClientUpdate
	stepUpdatingClient
	stepDone
)

const (
	dumpDir       = "/dump"
	legacyDumpDir = "/client/dump"
)

type envMenuComplete string
type regionMenuComplete string
type integrationMenuComplete string
type calcBatchesComplete string
type batchMenuComplete string
type copyFilesComplete string

type dumpDirDetected struct {
	dir     string
	warning string
}

type cleanServerComplete struct {
	warning string
}

type confirmClientUpdateComplete string

type clientUpdateComplete struct {
	err error
}

type Model struct {
	config Config
	step   step

	envMenu          tui.MenuModel
	detectDumpDir    tui.SshCmdModel
	regionMenu       tui.MenuModel
	integrationMenu  tui.MenuModel
	calcBatches      tui.SshCmdModel
	batchMenu        tui.MenuModel
	copyBatchFiles   tui.SshCmdModel
	downloader       downloader.Model
	cleanServerFiles tui.SshCmdModel
	confirmClient    tui.MenuModel

	databaseName      string
	localDir          string
	clientUpdated     bool
	target            Target
	dumpDir           string
	batchesCalculated bool
	batchChoice       string
	copied            bool
	downloaded        bool
	cleaned           bool
	failure           string
	warnings          []string

	Program *tea.Program
}

func NewModel(config Config) *Model {
	names := make([]string, len(config.Envs))
	for i, env := range config.Envs {
		names[i] = env.Name
	}

	m := &Model{
		config:  config,
		step:    stepEnvMenu,
		envMenu: newMenu("Select "+config.ClientName+" Environment", names, func(s string) tea.Msg { return envMenuComplete(s) }),
	}

	if config.UpdatesLocalClient {
		databaseName, err := localDatabaseName()
		if err != nil {
			m.failure = err.Error()
			m.step = stepDone
			return m
		}
		m.databaseName = databaseName
	}

	localDir, err := os.Getwd()
	if err != nil {
		m.failure = fmt.Sprintf("Could not determine the current folder: %v", err)
		m.step = stepDone
		return m
	}
	m.localDir = localDir

	return m
}

func newMenu(title string, options []string, toMsg func(string) tea.Msg) tui.MenuModel {
	return tui.NewMenu(
		title,
		options,
		func(selected string) tea.Cmd {
			return func() tea.Msg {
				return toMsg(selected)
			}
		},
	)
}

func linesFromOutput(output string) []string {
	lines := []string{}

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines
}

// parseDumpDir takes the last line of output, in case a login banner sneaks
// onto stdout, and falls back to the legacy dump folder for anything unexpected.
func parseDumpDir(output string) string {
	lines := linesFromOutput(output)
	if len(lines) > 0 {
		last := lines[len(lines)-1]
		if last == dumpDir || last == legacyDumpDir {
			return last
		}
	}
	return legacyDumpDir
}

// Init quits right away when NewModel already failed, e.g. $DATABASE_NAME is missing.
func (m *Model) Init() tea.Cmd {
	if m.step == stepDone {
		return tea.Quit
	}
	return nil
}

func (m *Model) startIntegrationMenu() tea.Cmd {
	m.integrationMenu = newMenu(
		"Which Integration batch would you like?",
		m.config.integrationMenuItems(),
		func(s string) tea.Msg { return integrationMenuComplete(s) },
	)
	m.step = stepIntegrationMenu
	return m.integrationMenu.Init()
}

func (m *Model) startCleanup() tea.Cmd {
	m.cleanServerFiles = tui.NewShellCmdWithFallback(
		m.target.Env.SshServer,
		m.config.CleanupCmd(m.target, m.batchChoice, m.dumpDir),
		"Cleaning up files on the server...",
		func(output string) tea.Msg {
			return cleanServerComplete{}
		},
		func(err error) tea.Msg {
			return cleanServerComplete{warning: fmt.Sprintf("Could not clean up %s: %v", m.dumpDir, err)}
		},
	)
	m.step = stepCleanServerFiles
	return m.cleanServerFiles.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case envMenuComplete:
		m.target.Env = m.config.findEnv(string(msg))
		m.detectDumpDir = tui.NewShellCmdWithFallback(
			m.target.Env.SshServer,
			fmt.Sprintf("if [ -d %s ]; then echo %s; else echo %s; fi", dumpDir, dumpDir, legacyDumpDir),
			"Checking for the remote dump folder...",
			func(output string) tea.Msg {
				return dumpDirDetected{dir: parseDumpDir(output)}
			},
			func(err error) tea.Msg {
				return dumpDirDetected{
					dir:     legacyDumpDir,
					warning: fmt.Sprintf("Could not check the dump folder (%v), fell back to %s", err, legacyDumpDir),
				}
			},
		)
		m.step = stepDetectDumpDir
		return m, m.detectDumpDir.Init()

	case dumpDirDetected:
		m.dumpDir = msg.dir
		if msg.warning != "" {
			m.warnings = append(m.warnings, msg.warning)
		}
		if len(m.config.Regions) == 0 {
			return m, m.startIntegrationMenu()
		}

		names := make([]string, len(m.config.Regions))
		for i, region := range m.config.Regions {
			names[i] = region.Name
		}
		m.regionMenu = newMenu("Which Region?", names, func(s string) tea.Msg { return regionMenuComplete(s) })
		m.step = stepRegionMenu
		return m, m.regionMenu.Init()

	case regionMenuComplete:
		m.target.Region = m.config.findRegion(string(msg))
		return m, m.startIntegrationMenu()

	case integrationMenuComplete:
		m.target.Integration = string(msg)
		m.calcBatches = tui.NewShellCmd(
			m.target.Env.SshServer,
			m.config.ListBatchesCmd(m.target),
			"Calculating batches...",
			func(output string) tea.Msg {
				return calcBatchesComplete(output)
			},
		)
		m.step = stepCalcBatches
		return m, m.calcBatches.Init()

	case calcBatchesComplete:
		batches := linesFromOutput(string(msg))
		if len(batches) == 0 {
			m.failure = "No batches found in this environment."
			m.step = stepDone
			return m, tea.Quit
		}

		m.batchesCalculated = true
		m.batchMenu = newMenu("Please select batch number", batches, func(s string) tea.Msg { return batchMenuComplete(s) })
		m.step = stepBatchMenu
		return m, m.batchMenu.Init()

	case batchMenuComplete:
		m.batchChoice = string(msg)
		m.copyBatchFiles = tui.NewShellCmd(
			m.target.Env.SshServer,
			m.config.CopyBatchCmd(m.target, m.batchChoice, m.dumpDir),
			"Copying files to "+m.dumpDir+"...",
			func(output string) tea.Msg {
				return copyFilesComplete(output)
			},
		)
		m.step = stepCopyingBatchFiles
		return m, m.copyBatchFiles.Init()

	case copyFilesComplete:
		m.copied = true
		allFiles := linesFromOutput(string(msg))

		if missing := m.config.missingFiles(m.target, allFiles); len(missing) > 0 {
			m.failure = fmt.Sprintf(
				"Files %s do not exist in batch %s.\nPlease select a different batch.",
				strings.Join(missing, ", "),
				m.batchChoice,
			)
			return m, m.startCleanup()
		}

		fileNames := m.config.filesToDownload(m.target, allFiles)
		if len(fileNames) == 0 {
			m.failure = "No files to download in batch " + m.batchChoice + "."
			return m, m.startCleanup()
		}

		m.downloader = downloader.NewModel(fileNames)
		downloadFiles := func() tea.Msg {
			return downloader.DownloadFiles(fileNames, m.dumpDir, m.target.Env.SshServer, m.Program)
		}
		m.step = stepDownloading
		return m, downloadFiles

	case cleanServerComplete:
		if msg.warning != "" {
			m.warnings = append(m.warnings, msg.warning)
		} else {
			m.cleaned = true
		}

		if m.config.UpdatesLocalClient && m.failure == "" {
			m.confirmClient = newMenu(
				fmt.Sprintf(
					"Update local %s Client? (integrationSrcPath = %s, integrationMoveFiles = false)",
					m.target.ClientCode(),
					m.localDir,
				),
				[]string{"Yes", "No"},
				func(s string) tea.Msg { return confirmClientUpdateComplete(s) },
			)
			m.step = stepConfirmClientUpdate
			return m, m.confirmClient.Init()
		}

		m.step = stepDone
		return m, tea.Quit

	case confirmClientUpdateComplete:
		if string(msg) != "Yes" {
			m.step = stepDone
			return m, tea.Quit
		}

		databaseName, clientCode, localDir := m.databaseName, m.target.ClientCode(), m.localDir
		m.step = stepUpdatingClient
		return m, func() tea.Msg {
			return clientUpdateComplete{err: updateLocalClient(databaseName, clientCode, localDir)}
		}

	case clientUpdateComplete:
		if msg.err != nil {
			m.warnings = append(m.warnings, "Local Client not updated: "+msg.err.Error())
		} else {
			m.clientUpdated = true
		}
		m.step = stepDone
		return m, tea.Quit

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	switch m.step {

	case stepEnvMenu:
		m.envMenu, cmd = m.envMenu.Update(msg)
		return m, cmd

	case stepDetectDumpDir:
		m.detectDumpDir, cmd = m.detectDumpDir.Update(msg)
		return m, cmd

	case stepRegionMenu:
		m.regionMenu, cmd = m.regionMenu.Update(msg)
		return m, cmd

	case stepIntegrationMenu:
		m.integrationMenu, cmd = m.integrationMenu.Update(msg)
		return m, cmd

	case stepCalcBatches:
		m.calcBatches, cmd = m.calcBatches.Update(msg)
		return m, cmd

	case stepBatchMenu:
		m.batchMenu, cmd = m.batchMenu.Update(msg)
		return m, cmd

	case stepCopyingBatchFiles:
		m.copyBatchFiles, cmd = m.copyBatchFiles.Update(msg)
		return m, cmd

	case stepDownloading:
		m.downloader, cmd = m.downloader.Update(msg)

		// This one that's the exception to the rule; moving to the next step here because of progress bar's weird paradigm
		if m.downloader.Done {
			m.downloaded = true
			if m.config.AfterDownload != nil {
				if err := m.config.AfterDownload(m.batchChoice); err != nil {
					m.warnings = append(m.warnings, err.Error())
				}
			}
			return m, m.startCleanup()
		}
		return m, cmd

	case stepCleanServerFiles:
		m.cleanServerFiles, cmd = m.cleanServerFiles.Update(msg)
		return m, cmd

	case stepConfirmClientUpdate:
		m.confirmClient, cmd = m.confirmClient.Update(msg)
		return m, cmd

	case stepDone:
		return m, tea.Quit
	}

	return m, nil
}

func (m *Model) completedTodosView() string {
	greenStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#8aff8a")).Italic(true)
	completedTodos := ""
	if m.step > stepEnvMenu {
		completedTodos += "\n  ✔ " + m.config.ClientName + " environment chosen"
	}
	if m.step > stepDetectDumpDir {
		completedTodos += "\n  ✔ Using remote dump folder " + m.dumpDir
	}
	if m.step > stepRegionMenu && m.target.Region.Name != "" {
		completedTodos += "\n  ✔ Region " + m.target.Region.Name + " chosen"
	}
	if m.step > stepIntegrationMenu {
		completedTodos += "\n  ✔ Integration type selected"
	}
	if m.batchesCalculated {
		completedTodos += "\n  ✔ Batches calculated"
	}
	if m.step > stepBatchMenu && m.batchChoice != "" {
		completedTodos += "\n  ✔ Batch " + m.batchChoice + " chosen"
	}
	if m.copied {
		completedTodos += "\n  ✔ Files copied to " + m.dumpDir
	}
	if m.downloaded {
		completedTodos += "\n  ✔ All files in batch " + m.batchChoice + " downloaded"
	}
	if m.cleaned {
		completedTodos += "\n  ✔ Cleaned out files in " + m.dumpDir
	}
	if m.clientUpdated {
		completedTodos += "\n  ✔ Local " + m.target.ClientCode() + " Client pointed at " + m.localDir
	}
	completedTodos += "\n\n"

	return greenStyle.Render(completedTodos)
}

func (m *Model) doneView() string {
	redStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	yellowStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	magentaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("13"))

	var lines []string
	for _, warning := range m.warnings {
		lines = append(lines, yellowStyle.Render("  "+warning))
	}

	if m.failure != "" {
		for _, line := range strings.Split(m.failure, "\n") {
			lines = append(lines, redStyle.Render("  "+line))
		}
		return strings.Join(lines, "\n") + "\n"
	}

	if m.config.RunHint != nil {
		if hint := m.config.RunHint(m.target); hint != "" {
			lines = append(
				lines,
				yellowStyle.Render("  Run the "+m.config.ClientName+" integration locally with:"),
				magentaStyle.Render("  "+hint),
			)
		}
	}

	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func (m *Model) View() string {
	width := 80 // or get from Bubble Tea window size messages
	title := lipgloss.Place(
		width,
		1,
		lipgloss.Center,
		lipgloss.Center,
		lipgloss.NewStyle().
			Bold(true).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("63")). // blue-ish
			Foreground(lipgloss.Color("#FFA500")).  // orange
			Padding(0, 1).
			Render("  "+m.config.ClientName+" Integration Setup  "),
	)

	var body string
	switch m.step {
	case stepEnvMenu:
		body = m.envMenu.View()

	case stepDetectDumpDir:
		body = m.detectDumpDir.View()

	case stepRegionMenu:
		body = m.regionMenu.View()

	case stepIntegrationMenu:
		body = m.integrationMenu.View()

	case stepCalcBatches:
		body = m.calcBatches.View()

	case stepBatchMenu:
		body = m.batchMenu.View()

	case stepCopyingBatchFiles:
		body = m.copyBatchFiles.View()

	case stepDownloading:
		body = m.downloader.View()

	case stepCleanServerFiles:
		body = m.cleanServerFiles.View()

	case stepConfirmClientUpdate:
		body = m.confirmClient.View()

	case stepUpdatingClient:
		body = "\n\n  Updating local " + m.target.ClientCode() + " Client..."

	case stepDone:
		body = m.doneView()

	default:
		body = "unknown state"
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		m.completedTodosView(),
		body,
	)
}
