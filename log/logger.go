package log

import (
	"artboard-v2/log/color"
	"fmt"
	"os"
	"time"
)

const (
	defaultLevel  = Info
	nameSeparator = " » "
	dateFormat    = "2006-01-02 15:04:05"
	stderrLevel   = Error
)

type Logger struct {
	name     string
	fullName string

	level          Level
	effectiveLevel Level

	parent   *Logger
	children []*Logger
}

func New(name string) *Logger {
	return &Logger{
		name:           name,
		fullName:       name,
		level:          defaultLevel,
		effectiveLevel: defaultLevel,
		children:       make([]*Logger, 0),
	}
}

func (logger *Logger) Name() string {
	return logger.name
}

func (logger *Logger) Level() Level {
	return logger.level
}

func updateEffectiveLevel(logger *Logger, level Level) {
	if logger.parent == nil {
		logger.effectiveLevel = level
	} else {
		parent := logger.parent
		if parent.effectiveLevel > level {
			logger.effectiveLevel = parent.effectiveLevel
		} else {
			logger.effectiveLevel = level
		}
	}

	for _, child := range logger.children {
		updateEffectiveLevel(child, logger.effectiveLevel)
	}
}

func (logger *Logger) SetLevel(level Level) {
	if level != logger.level {
		updateEffectiveLevel(logger, level)
	}
}

func (logger *Logger) Parent() *Logger {
	return logger.parent
}

func (logger *Logger) Children() []*Logger {
	return logger.children
}

func (logger *Logger) Child(name string) *Logger {
	for _, child := range logger.children {
		if child.name == name {
			return child
		}
	}

	return nil
}

func (logger *Logger) CreateChild(name string) *Logger {
	if child := logger.Child(name); child != nil {
		return child
	}

	child := New(name)
	child.parent = logger
	child.effectiveLevel = logger.effectiveLevel
	child.fullName = logger.fullName + nameSeparator + name

	logger.children = append(logger.children, child)
	return child
}

func (logger *Logger) Log(level Level, message string, arguments ...interface{}) {
	if level <= logger.effectiveLevel {
		text := fmt.Sprintf("%s %s %s: %s\n",
			color.Gray+time.Now().Format(dateFormat),
			level.Color()+level.String()+color.Reset,
			color.Bold+logger.fullName+color.Reset,
			fmt.Sprintf(message, arguments...),
		)

		if level <= stderrLevel {
			_, _ = os.Stderr.WriteString(text)
		} else {
			_, _ = os.Stdout.WriteString(text)
		}
	}
}

func (logger *Logger) Fatal(message string, arguments ...interface{}) {
	logger.Log(Fatal, message, arguments...)
}

func (logger *Logger) Error(message string, arguments ...interface{}) {
	logger.Log(Error, message, arguments...)
}

func (logger *Logger) Warn(message string, arguments ...interface{}) {
	logger.Log(Warn, message, arguments...)
}

func (logger *Logger) Info(message string, arguments ...interface{}) {
	logger.Log(Info, message, arguments...)
}

func (logger *Logger) Debug(message string, arguments ...interface{}) {
	logger.Log(Debug, message, arguments...)
}
