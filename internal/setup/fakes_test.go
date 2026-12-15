package setup

import (
	"errors"
	"testing"

	"github.com/sendyhalim/dotfiles/internal/model"
)

// The fakes in this file stand in for the data layer. Each keeps its state in memory, so a test
// can call Apply and then ask Check what the item sees, without touching the real machine.

// fakeFileSystem remembers what sits at each path, and the text of each file. It does not model
// parent folders: a link reached through another link is covered by the tests in
// real_file_system_test.go instead.
type fakeFileSystem struct {
	stateByPath map[string]model.PathState
	textByPath  map[string]string
}

func newFakeFileSystem() *fakeFileSystem {
	return &fakeFileSystem{
		stateByPath: map[string]model.PathState{},
		textByPath:  map[string]string{},
	}
}

func (fileSystem *fakeFileSystem) addFileWithText(path string, text string) {
	fileSystem.addFile(path)
	fileSystem.textByPath[path] = text
}

func (fileSystem *fakeFileSystem) addFile(path string) {
	fileSystem.stateByPath[path] = model.PathState{Kind: model.PathKindFile}
}

func (fileSystem *fakeFileSystem) addDirectory(path string) {
	fileSystem.stateByPath[path] = model.PathState{Kind: model.PathKindDirectory}
}

func (fileSystem *fakeFileSystem) addSymbolicLink(link model.SymbolicLink) {
	fileSystem.stateByPath[link.LinkPath] = model.PathState{
		Kind:           model.PathKindSymbolicLink,
		LinkTargetPath: link.TargetPath,
	}
}

// resolve follows symbolic links until it reaches something that is not a link.
func (fileSystem *fakeFileSystem) resolve(path string) model.PathState {
	pathState, isKnown := fileSystem.stateByPath[path]

	if !isKnown {
		return model.PathState{Kind: model.PathKindAbsent}
	}

	if pathState.Kind == model.PathKindSymbolicLink {
		return fileSystem.resolve(pathState.LinkTargetPath)
	}

	return pathState
}

func (fileSystem *fakeFileSystem) DoesPathExist(path string) (bool, error) {
	return fileSystem.resolve(path).Kind != model.PathKindAbsent, nil
}

func (fileSystem *fakeFileSystem) IsDirectory(path string) (bool, error) {
	return fileSystem.resolve(path).Kind == model.PathKindDirectory, nil
}

func (fileSystem *fakeFileSystem) DescribePath(path string) (model.PathState, error) {
	pathState, isKnown := fileSystem.stateByPath[path]

	if !isKnown {
		return model.PathState{Kind: model.PathKindAbsent}, nil
	}

	return pathState, nil
}

func (fileSystem *fakeFileSystem) CreateSymbolicLink(link model.SymbolicLink) error {
	_, isTaken := fileSystem.stateByPath[link.LinkPath]

	if isTaken {
		return errors.New("file exists: " + link.LinkPath)
	}

	fileSystem.addSymbolicLink(link)

	return nil
}

func (fileSystem *fakeFileSystem) RemoveSymbolicLink(path string) error {
	if fileSystem.stateByPath[path].Kind != model.PathKindSymbolicLink {
		return errors.New("not a symbolic link: " + path)
	}

	delete(fileSystem.stateByPath, path)

	return nil
}

func (fileSystem *fakeFileSystem) CreateDirectory(path string) error {
	fileSystem.addDirectory(path)

	return nil
}

func (fileSystem *fakeFileSystem) ReadFile(path string) (string, error) {
	if fileSystem.resolve(path).Kind != model.PathKindFile {
		return "", errors.New("no such file: " + path)
	}

	return fileSystem.textByPath[path], nil
}

// fakePackageManager remembers which packages are installed.
type fakePackageManager struct {
	isInstalledByPackage map[string]bool
	refreshError         error
	installError         error
}

func (packageManager *fakePackageManager) ListMissingPackages(packages []string) ([]string, error) {
	missingPackages := []string{}

	for _, packageName := range packages {
		if !packageManager.isInstalledByPackage[packageName] {
			missingPackages = append(missingPackages, packageName)
		}
	}

	return missingPackages, nil
}

func (packageManager *fakePackageManager) RefreshPackageLists() error {
	return packageManager.refreshError
}

func (packageManager *fakePackageManager) InstallPackages(packages []string) error {
	if packageManager.installError != nil {
		return packageManager.installError
	}

	for _, packageName := range packages {
		packageManager.isInstalledByPackage[packageName] = true
	}

	return nil
}

// fakeGitClient "clones" by adding a folder to the fake filesystem.
type fakeGitClient struct {
	fileSystem *fakeFileSystem
	latestTag  string
	// lastCloneRequest and checkedOutRevision are what the fake remote was last asked to do.
	lastCloneRequest   model.GitCloneRequest
	checkedOutRevision string
}

func (gitClient *fakeGitClient) Clone(request model.GitCloneRequest) error {
	gitClient.lastCloneRequest = request
	gitClient.fileSystem.addDirectory(request.DirectoryPath)

	return nil
}

func (gitClient *fakeGitClient) FindLatestTag(directoryPath string) (string, error) {
	return gitClient.latestTag, nil
}

func (gitClient *fakeGitClient) CheckOut(request model.GitCheckoutRequest) error {
	gitClient.checkedOutRevision = request.Revision

	return nil
}

// fakeFileDownloader "downloads" by adding a file to the fake filesystem.
type fakeFileDownloader struct {
	fileSystem *fakeFileSystem
}

func (downloader *fakeFileDownloader) Download(request model.DownloadRequest) error {
	downloader.fileSystem.addFile(request.FilePath)

	return nil
}

// fakeLoginShells remembers one user's login shell and the list of allowed shells.
type fakeLoginShells struct {
	loginShellPath string
	allowedShells  []string
}

func (loginShells *fakeLoginShells) ReadLoginShellPath(userName string) (string, error) {
	return loginShells.loginShellPath, nil
}

func (loginShells *fakeLoginShells) IsShellAllowed(shellPath string) (bool, error) {
	for _, allowedShell := range loginShells.allowedShells {
		if allowedShell == shellPath {
			return true, nil
		}
	}

	return false, nil
}

func (loginShells *fakeLoginShells) AllowShell(shellPath string) error {
	loginShells.allowedShells = append(loginShells.allowedShells, shellPath)

	return nil
}

// ChangeLoginShell refuses a shell that is not allowed, the way the real `chsh` does.
func (loginShells *fakeLoginShells) ChangeLoginShell(shellPath string) error {
	isAllowed, _ := loginShells.IsShellAllowed(shellPath)

	if !isAllowed {
		return errors.New(shellPath + " is not an allowed shell")
	}

	loginShells.loginShellPath = shellPath

	return nil
}

// fakePrograms knows which programs and tools are installed.
type fakePrograms struct {
	programPathByName map[string]string
	isXcodeInstalled  bool
}

func (programs *fakePrograms) FindProgram(program string) (string, bool) {
	programPath, isInstalled := programs.programPathByName[program]

	return programPath, isInstalled
}

func (programs *fakePrograms) IsXcodeCommandLineToolsInstalled() (bool, error) {
	return programs.isXcodeInstalled, nil
}

// fakeUserServices remembers the state of one service.
type fakeUserServices struct {
	isSessionRunning bool
	isEnabled        bool
	isRunning        bool
}

func (services *fakeUserServices) IsSessionRunning() (bool, error) {
	return services.isSessionRunning, nil
}

func (services *fakeUserServices) IsServiceEnabled(serviceName string) (bool, error) {
	return services.isEnabled, nil
}

func (services *fakeUserServices) IsServiceRunning(serviceName string) (bool, error) {
	return services.isRunning, nil
}

func (services *fakeUserServices) ReloadServiceFiles() error {
	return nil
}

func (services *fakeUserServices) EnableAndStartService(serviceName string) error {
	services.isEnabled = true
	services.isRunning = true

	return nil
}

// latestLongTermSupportVersion is the version the fake nvm installs as the default.
const latestLongTermSupportVersion = "26.14.0"

// fakeNodeVersionManager remembers nvm's default Node.js version. Empty means "no default".
type fakeNodeVersionManager struct {
	isInstalled    bool
	defaultVersion string
}

func (nodeVersionManager *fakeNodeVersionManager) IsInstalled() (bool, error) {
	return nodeVersionManager.isInstalled, nil
}

func (nodeVersionManager *fakeNodeVersionManager) HasDefaultVersion() (bool, error) {
	return nodeVersionManager.defaultVersion != "", nil
}

func (nodeVersionManager *fakeNodeVersionManager) InstallLatestLongTermSupportAsDefault() error {
	nodeVersionManager.defaultVersion = latestLongTermSupportVersion

	return nil
}

// fakeWindowShortcuts remembers the key combinations of each window action.
type fakeWindowShortcuts struct {
	keyCombinationsByAction map[string][]string
	// otherActionsByKeyCombination names the other shortcuts that already use a key
	// combination. A key combination that is not in the map is free.
	otherActionsByKeyCombination map[string][]string
	// writeCount is how many times the key combinations of any action were changed.
	writeCount int
}

func (windowShortcuts *fakeWindowShortcuts) ReadKeyCombinations(action string) ([]string, error) {
	return windowShortcuts.keyCombinationsByAction[action], nil
}

func (windowShortcuts *fakeWindowShortcuts) WriteKeyCombinations(
	shortcutKeys model.WindowShortcutKeys,
) error {
	windowShortcuts.keyCombinationsByAction[shortcutKeys.Action] = shortcutKeys.KeyCombinations
	windowShortcuts.writeCount++

	return nil
}

func (windowShortcuts *fakeWindowShortcuts) ListOtherActionsUsing(
	keyCombinationUse model.KeyCombinationUse,
) ([]string, error) {
	return windowShortcuts.otherActionsByKeyCombination[keyCombinationUse.KeyCombination], nil
}

// fakeNetworkManager copies settings files inside the fake filesystem.
type fakeNetworkManager struct {
	fileSystem *fakeFileSystem
	// reloadCount is how many times NetworkManager was asked to read its settings again.
	reloadCount int
}

func (networkManager *fakeNetworkManager) InstallSettingsFile(
	request model.FileCopyRequest,
) error {
	text, err := networkManager.fileSystem.ReadFile(request.SourcePath)

	if err != nil {
		return err
	}

	networkManager.fileSystem.addFileWithText(request.DestinationPath, text)

	return nil
}

func (networkManager *fakeNetworkManager) ReloadSettings() error {
	networkManager.reloadCount++

	return nil
}

func assertStatus(t *testing.T, item Item, wantedStatus Status) CheckResult {
	t.Helper()

	checkResult, err := item.Check()

	if err != nil {
		t.Fatalf("Check of %q returned an error: %v", item.Name(), err)
	}

	if checkResult.Status != wantedStatus {
		t.Fatalf(
			"Check of %q: status is %q (detail %q), wanted %q",
			item.Name(), checkResult.Status, checkResult.Detail, wantedStatus,
		)
	}

	return checkResult
}

func assertApplySucceeds(t *testing.T, item Item) {
	t.Helper()

	err := item.Apply()

	if err != nil {
		t.Fatalf("Apply of %q returned an error: %v", item.Name(), err)
	}
}

func ignoreItemInstallStarting(itemName string) {}

func ignoreWarning(message string) {}
