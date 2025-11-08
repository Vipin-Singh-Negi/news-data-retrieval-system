package logger

import (
"reflect"

"go.uber.org/zap"
"go.uber.org/zap/zapcore"
lumberjack "gopkg.in/natefinch/lumberjack.v2"
)

type LoggerConnecter interface {
OnInitLogger(logLevel string, logFile string) bool
}

type Logger struct {
Log *zap.Logger
}

func (log *Logger) OnInitLogger(logLevel string, logFile string) bool {
encConfig := zapcore.EncoderConfig{
MessageKey:  "message",
LevelKey:    "level",
EncodeLevel: zapcore.LowercaseLevelEncoder,
TimeKey:     "time",
EncodeTime:  zapcore.ISO8601TimeEncoder,
CallerKey:    "caller",
EncodeCaller: zapcore.ShortCallerEncoder,
}

w := zapcore.AddSync(&lumberjack.Logger{
Filename:  logFile,
MaxSize:   20,
LocalTime: true,
})

core := zapcore.NewCore(
zapcore.NewJSONEncoder(encConfig),
w,
zap.NewAtomicLevelAt(translateLogLevel(logLevel)),
)

logger := zap.New(core, zap.AddCaller())
log.Log = logger

return true
}

func translateLogLevel(logLevel string) zapcore.Level {
if logLevel == "info" {
return zapcore.InfoLevel
} else if logLevel == "error" {
return zapcore.ErrorLevel
} else if logLevel == "debug" {
return zapcore.DebugLevel
} else if logLevel == "warning" {
return zapcore.WarnLevel
} else {
return zapcore.PanicLevel
}
}

func (l *Logger) WithFields(fields map[string]string) *Logger {
newLogger := l.Log.With(zap.Any("fields", fields))
return &Logger{newLogger}
}

func (l *Logger) logWithData(logLevel, msg string, data interface{}, callerSkipLevel int) {
if reflect.TypeOf(data).Kind() != reflect.Struct && reflect.TypeOf(data).Kind() != reflect.Map {
l.getSugarLoglnFunc(logLevel, callerSkipLevel+1)(msg, data)
return
}
l.getLogFunc(logLevel, callerSkipLevel+1)(msg, zap.Any("data", data))
}

func (l *Logger) InfoWithData(msg string, data interface{}) {
l.logWithData("info", msg, data, 1)
}

func (l *Logger) DebugWithData(msg string, data interface{}) {
l.logWithData("debug", msg, data, 1)
}

func (l *Logger) ErrorWithData(msg string, data interface{}) {
l.logWithData("error", msg, data, 1)
}

func (l *Logger) WarnWithData(msg string, data interface{}) {
l.logWithData("warn", msg, data, 1)
}

func (l *Logger) getLogFunc(logLevel string, callerSkipLevel int) func(string, ...zapcore.Field) {
logger := l.Log.WithOptions(zap.AddCallerSkip(callerSkipLevel))

switch logLevel {
case "info":
return logger.Info
case "debug":
return logger.Debug
case "error":
return logger.Error
case "warn":
return logger.Warn
default:
return logger.Info
}
}

func (l *Logger) getSugarLoglnFunc(logLevel string, callerSkipLevel int) func(args ...interface{}) {
logger := l.Log.WithOptions(zap.AddCallerSkip(callerSkipLevel))

switch logLevel {
case "info":
return logger.Sugar().Infoln
case "debug":
return logger.Sugar().Debugln
case "error":
return logger.Sugar().Errorln
case "warn":
return logger.Sugar().Warnln
default:
return logger.Sugar().Infoln
}
}
