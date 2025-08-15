package logger

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type Logger struct {
	*logrus.Logger
}

// getProjectRoot attempts to find the project root by looking for common indicators
func getProjectRoot() string {
	// Get the current working directory or caller's directory
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)

	// Walk up the directory tree looking for go.mod, .git, or other project indicators
	for {
		// Check for go.mod file (most reliable for Go projects)
		if _, err := filepath.Glob(filepath.Join(dir, "go.mod")); err == nil {
			if matches, _ := filepath.Glob(filepath.Join(dir, "go.mod")); len(matches) > 0 {
				return dir
			}
		}

		// Check for .git directory
		if _, err := filepath.Glob(filepath.Join(dir, ".git")); err == nil {
			if matches, _ := filepath.Glob(filepath.Join(dir, ".git")); len(matches) > 0 {
				return dir
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root directory, fallback to current directory
			break
		}
		dir = parent
	}

	// If we can't find project root, return empty string to use full path
	return ""
}

// trimPathToProjectRoot removes the absolute path up to the project root
func trimPathToProjectRoot(fullPath string) string {
	projectRoot := getProjectRoot()
	if projectRoot == "" {
		return fullPath
	}

	// Make the project root path absolute for comparison
	absProjectRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return fullPath
	}

	// Make the full path absolute for comparison
	absFullPath, err := filepath.Abs(fullPath)
	if err != nil {
		return fullPath
	}

	// Get relative path from project root
	relPath, err := filepath.Rel(absProjectRoot, absFullPath)
	if err != nil {
		return fullPath
	}

	// If the relative path starts with "..", it's outside project root
	if strings.HasPrefix(relPath, "..") {
		return fullPath
	}

	return relPath
}

// trimFunctionName removes the full module path from function name, keeping only the relative path
func trimFunctionName(fullFunctionName string) string {
	projectRoot := getProjectRoot()
	if projectRoot == "" {
		return fullFunctionName
	}

	// Try to read go.mod to get the module name
	goModPath := filepath.Join(projectRoot, "go.mod")
	if content, err := filepath.Glob(goModPath); err == nil && len(content) > 0 {
		// For this example, we'll extract from the function name pattern
		// Function names typically look like: "github.com/dejavu-project/services/hermes/internal/websocket.(*KlineWebsocket).Start"
		parts := strings.Split(fullFunctionName, "/")
		if len(parts) >= 3 {
			// Find where the actual project structure starts
			// Look for common patterns or just take the last few parts
			for i, part := range parts {
				if strings.Contains(part, ".") && i > 0 {
					// This part contains a package name with methods, reconstruct from here
					return strings.Join(parts[i-1:], "/")
				}
			}
		}
	}

	// Fallback: if we can't parse it properly, just return the last part after the last slash
	if lastSlash := strings.LastIndex(fullFunctionName, "/"); lastSlash != -1 && lastSlash < len(fullFunctionName)-1 {
		return fullFunctionName[lastSlash+1:]
	}

	return fullFunctionName
}

// SetLogFormat sets the log output format for the application.
// It supports "json" and "text" formats, which configure the logrus
// logger to use JSON or plain text output, respectively. If an unsupported
// format is specified, the function will panic.
//   - "json": Sets the logger to output JSON formatted logs with RFC3339
//     timestamp.
//   - "text": Sets the logger to output plain text logs with full timestamp
//     and without colors, suitable for file output.
func SetLogFormat(format string) {
	// Enable caller info
	logrus.SetReportCaller(true)

	switch strings.ToLower(format) {
	case "json":
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339, // Timestamp format:
			PrettyPrint:     false,        // Force all fields to be quoted:
			// Trim long paths and show function name
			CallerPrettyfier: func(f *runtime.Frame) (function, file string) {
				relativePath := trimPathToProjectRoot(f.File)
				relativeFunction := trimFunctionName(f.Function)
				return relativeFunction, fmt.Sprintf("%s:%d", relativePath, f.Line)
			},
		})
	case "text":
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:          true,         // Enable full timestamp instead of just time since start:
			TimestampFormat:        time.RFC3339, // Customize timestamp layout:
			DisableColors:          true,         // Disable colors (good if piping to a file):
			ForceColors:            false,        // Force colors, even if not a TTY:
			DisableLevelTruncation: true,         // Disable truncation of the level string:
			// Also trim paths for text format
			CallerPrettyfier: func(f *runtime.Frame) (function, file string) {
				relativePath := trimPathToProjectRoot(f.File)
				relativeFunction := trimFunctionName(f.Function)
				return relativeFunction, fmt.Sprintf("%s:%d", relativePath, f.Line)
			},
		})
	default:
		panic(format)
	}
}

// SetLogLevel sets the logging level for the application.
// It supports "debug", "info", "warn", "error", and "fatal" levels,
// which correspond to the logrus log levels. If an unsupported level
// is specified, the function will panic.
func SetLogLevel(level string) {
	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		panic(level)
	}
	logrus.SetLevel(lvl)
}
