package setup

import (
	"fmt"
)

// The error types in this file are the business rules that can stop an item. Each is its own
// type, so a caller (and a test) can tell them apart with errors.As without reading the text.

// TargetMissingError means a link should point at a path that does not exist. A link to
// nothing looks installed but opens nothing.
type TargetMissingError struct {
	TargetPath string
}

func (err TargetMissingError) Error() string {
	return fmt.Sprintf("the target %s does not exist", err.TargetPath)
}

// RealFileInTheWayError means a real file or folder sits where a link or folder should be
// created. Somebody put it there, and replacing it could lose their work, so the person has to
// move it away themselves.
type RealFileInTheWayError struct {
	Path string
}

func (err RealFileInTheWayError) Error() string {
	return fmt.Sprintf("%s is a real file or folder; move it away and run this again", err.Path)
}

// ManualStepRequiredError means dotfilesctl can check this item but cannot install it, for
// example Homebrew, whose installer asks questions.
type ManualStepRequiredError struct {
	Instruction string
}

func (err ManualStepRequiredError) Error() string {
	return "dotfilesctl cannot do this step for you: " + err.Instruction
}

// ProgramMissingError means a program that an item needs is not installed.
type ProgramMissingError struct {
	Program string
}

func (err ProgramMissingError) Error() string {
	return err.Program + " is not installed"
}

// NoReleaseTagError means a git copy has no release tag to switch to.
type NoReleaseTagError struct {
	DirectoryPath string
}

func (err NoReleaseTagError) Error() string {
	return "the git copy in " + err.DirectoryPath + " has no release tag"
}

// NotDotfilesRepositoryError means the folder given as "the dotfiles repository" is not one.
// Without this check, every link would be created pointing at a path that does not exist.
type NotDotfilesRepositoryError struct {
	DirectoryPath string
}

func (err NotDotfilesRepositoryError) Error() string {
	return err.DirectoryPath + " is not the dotfiles repository (it has no zsh/zshrc)"
}
