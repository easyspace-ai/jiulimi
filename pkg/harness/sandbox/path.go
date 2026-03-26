package sandbox

import (
	"fmt"
	"path/filepath"
	"strings"
)

// PathTranslator handles virtual path to physical path translation
type PathTranslator struct {
	threadID  string
	baseDir   string
	skillsDir string
}

// NewPathTranslator creates a new PathTranslator
func NewPathTranslator(threadID, baseDir, skillsDir string) *PathTranslator {
	return &PathTranslator{
		threadID:  threadID,
		baseDir:   baseDir,
		skillsDir: skillsDir,
	}
}

// Virtual path constants
const (
	VirtualMountUserdata = "/mnt/user-data"
	VirtualMountSkills   = "/mnt/skills"
)

// ToVirtual translates a physical path to a virtual path
func (t *PathTranslator) ToVirtual(physicalPath string) (string, error) {
	threadDir := filepath.Join(t.baseDir, "threads", t.threadID, "user-data")

	// Check if it's under user-data
	if strings.HasPrefix(physicalPath, threadDir) {
		rel, err := filepath.Rel(threadDir, physicalPath)
		if err != nil {
			return "", err
		}
		return filepath.Join(VirtualMountUserdata, rel), nil
	}

	// Check if it's under skills
	if strings.HasPrefix(physicalPath, t.skillsDir) {
		rel, err := filepath.Rel(t.skillsDir, physicalPath)
		if err != nil {
			return "", err
		}
		return filepath.Join(VirtualMountSkills, rel), nil
	}

	return "", fmt.Errorf("path not in sandbox: %s", physicalPath)
}

// ToPhysical translates a virtual path to a physical path
func (t *PathTranslator) ToPhysical(virtualPath string) (string, error) {
	virtualPath = filepath.Clean(virtualPath)

	if strings.HasPrefix(virtualPath, VirtualMountUserdata+"/") || virtualPath == VirtualMountUserdata {
		rel := strings.TrimPrefix(virtualPath, VirtualMountUserdata)
		if rel == "" {
			rel = "/"
		}
		return filepath.Join(t.baseDir, "threads", t.threadID, "user-data", rel), nil
	}

	if strings.HasPrefix(virtualPath, VirtualMountSkills+"/") || virtualPath == VirtualMountSkills {
		rel := strings.TrimPrefix(virtualPath, VirtualMountSkills)
		if rel == "" {
			rel = "/"
		}
		return filepath.Join(t.skillsDir, rel), nil
	}

	return "", fmt.Errorf("invalid virtual path: %s", virtualPath)
}

// TranslateCommand translates virtual paths in a command
func (t *PathTranslator) TranslateCommand(command string) string {
	// Simple path translation for common patterns
	// This is a basic implementation - a real one would need proper parsing
	command = strings.ReplaceAll(command, VirtualMountUserdata, t.getPhysicalUserdata())
	command = strings.ReplaceAll(command, VirtualMountSkills, t.skillsDir)
	return command
}

func (t *PathTranslator) getPhysicalUserdata() string {
	return filepath.Join(t.baseDir, "threads", t.threadID, "user-data")
}
