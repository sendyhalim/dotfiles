package main

import (
	"runtime/debug"
)

// commitHashPrefixLength is how many characters of the commit hash are shown. It is the length
// GitHub shows, for example "6878f91".
const commitHashPrefixLength = 7

// The names Go uses for the git facts it writes into a program while building it. Go does this
// by itself when the program is built inside a git repository and git is installed.
const (
	buildSettingCommitHash            = "vcs.revision"
	buildSettingHasUncommittedChanges = "vcs.modified"
	buildSettingValueTrue             = "true"
)

const (
	buildLinePrefix                      = "Build: commit "
	buildLineSuffixForUncommittedChanges = " plus uncommitted changes"
	buildLineForUnknownCommit            = "Build: unknown commit (built without git information)"
	buildLineSeparatorBeforeBuildTime    = ", built on "
)

// buildTime is when this program was built, for example "2026-12-09 14:03 +0700". install.sh
// fills it in while building, with the Go build option `-ldflags "-X main.buildTime=<time>"`.
// Go itself only records the time of the commit, not the time of the build. A program built
// with a plain `go build` has no build time filled in.
var buildTime = ""

// describeBuild returns the line that says which build this program is: the commit of the
// dotfiles repository it was built from, and when it was built. For example
// "Build: commit 6878f91, built on 2026-12-09 14:03 +0700". The time is left out when it is not
// known.
func describeBuild() string {
	if buildTime == "" {
		return describeBuildCommit()
	}

	return describeBuildCommit() + buildLineSeparatorBeforeBuildTime + buildTime
}

// describeBuildCommit returns the part of the build line about the commit, for example
// "Build: commit 6878f91". It adds "plus uncommitted changes" when the code had changes that
// were not committed yet, because then the commit alone does not say which code is running.
func describeBuildCommit() string {
	buildInfo, hasBuildInfo := debug.ReadBuildInfo()

	if !hasBuildInfo {
		return buildLineForUnknownCommit
	}

	commitHash := ""
	hasUncommittedChanges := false

	for _, buildSetting := range buildInfo.Settings {
		if buildSetting.Key == buildSettingCommitHash {
			commitHash = buildSetting.Value
		}

		if buildSetting.Key == buildSettingHasUncommittedChanges {
			hasUncommittedChanges = buildSetting.Value == buildSettingValueTrue
		}
	}

	// A program built outside a git repository, or on a laptop without git, has no commit.
	if commitHash == "" {
		return buildLineForUnknownCommit
	}

	buildLine := buildLinePrefix + shortenCommitHash(commitHash)

	if hasUncommittedChanges {
		buildLine += buildLineSuffixForUncommittedChanges
	}

	return buildLine
}

// shortenCommitHash returns the first characters of a commit hash, the way GitHub shows it.
func shortenCommitHash(commitHash string) string {
	if len(commitHash) <= commitHashPrefixLength {
		return commitHash
	}

	return commitHash[:commitHashPrefixLength]
}
