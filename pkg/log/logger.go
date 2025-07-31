package log

import (
	"fmt"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type Logger struct {
	*logrus.Logger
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

	// Enable recording of caller info
	logrus.SetReportCaller(true)

	switch strings.ToLower(format) {
	case "json":
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339, // Timestamp format:
			PrettyPrint:     false,        // Force all fields to be quoted:
			// Trim long paths and show function name
			CallerPrettyfier: func(f *runtime.Frame) (funcName, fileLine string) {
				return path.Base(f.Function), path.Join(path.Base(path.Dir(f.File)), path.Base(f.File)) + ":" + fmt.Sprint(f.Line)
			},
		})
	case "text":
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:          true,         // Enable full timestamp instead of just time since start:
			TimestampFormat:        time.RFC3339, // Customize timestamp layout:
			DisableColors:          true,         // Disable colors (good if piping to a file):
			ForceColors:            false,        // Force colors, even if not a TTY:
			DisableLevelTruncation: true,         // Disable truncation of the level string:
		})
	default:
		panic(format)
	}
}
