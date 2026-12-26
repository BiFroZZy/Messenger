package logger

import (
	"os"
	"fmt"
	"time"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog"
)

func Logger() zerolog.Logger{
	option := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor: true,
		FormatLevel: func(i interface{}) string {
			return strings.ToUpper(fmt.Sprintf("[%s]", i))
		},
		FormatMessage: func(i interface{}) string {
			return fmt.Sprintf("| %s |", i)
		},
		FormatCaller: func(i interface{}) string {
			return filepath.Base(fmt.Sprintf("%s", i))
		},
	}
	return zerolog.New(option).With().Caller().Logger()
}