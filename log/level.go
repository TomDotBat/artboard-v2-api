package log

import (
	"artboard-v2/log/color"
	"math"
	"strings"
)

type Level uint16

const (
	Off   Level = 0
	Fatal Level = 100
	Error Level = 200
	Warn  Level = 300
	Info  Level = 400
	Debug Level = 500
	All   Level = math.MaxUint16
)

func (level Level) String() string {
	switch level {
	case Fatal:
		return "FATAL"
	case Error:
		return "ERROR"
	case Warn:
		return "WARN"
	case Info:
		return "INFO"
	case Debug:
		return "DEBUG"
	default:
		return "UNKNOWN"
	}
}

func (level Level) Color() string {
	switch level {
	case Fatal:
		return color.RedBackground + color.White
	case Error:
		return color.Red
	case Warn:
		return color.Yellow
	case Info:
		return color.Green
	case Debug:
		return color.Blue
	default:
		return color.PurpleBackground + color.White
	}
}

func LevelByName(name string) Level {
	switch strings.ToUpper(name) {
	case "FATAL":
		return Fatal
	case "ERROR":
		return Error
	case "WARN":
		return Warn
	case "INFO":
		return Info
	case "DEBUG":
		return Debug
	default:
		return All
	}
}
