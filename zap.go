package logrus_zap_hook

import (
	"runtime"

	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ZapHook struct {
	Logger *zap.Logger
}

func NewZapHook(logger *zap.Logger) (*ZapHook, error) {
	return &ZapHook{
		Logger: logger,
	}, nil
}

func (hook *ZapHook) Fire(entry *logrus.Entry) error {
	fields := make([]zap.Field, 0, 10)

	for key, value := range entry.Data {
		if key == logrus.ErrorKey {
			// Be defensive: the "error" field may sometimes be a string (e.g. err.Error())
			// or some other type. Only use zap.Error when the value is actually an error
			// to avoid a panic from a failed type assertion.
			// Would have shown as:
			// - 	interface conversion: string is not error: missing method Error
			// -    interface conversion: interface is nil, not error
			if errVal, ok := value.(error); ok {
				fields = append(fields, zap.Error(errVal))
			} else if strVal, ok := value.(string); ok {
				fields = append(fields, zap.String(key, strVal))
			} else {
				fields = append(fields, zap.Any(key, value))
			}
		} else {
			fields = append(fields, zap.Any(key, value))
		}
	}

	switch entry.Level {
	case logrus.PanicLevel:
		hook.Write(zapcore.PanicLevel, entry.Message, fields, entry.Caller)
	case logrus.FatalLevel:
		hook.Write(zapcore.FatalLevel, entry.Message, fields, entry.Caller)
	case logrus.ErrorLevel:
		hook.Write(zapcore.ErrorLevel, entry.Message, fields, entry.Caller)
	case logrus.WarnLevel:
		hook.Write(zapcore.WarnLevel, entry.Message, fields, entry.Caller)
	case logrus.InfoLevel:
		hook.Write(zapcore.InfoLevel, entry.Message, fields, entry.Caller)
	case logrus.DebugLevel, logrus.TraceLevel:
		hook.Write(zapcore.DebugLevel, entry.Message, fields, entry.Caller)
	}

	return nil
}

func (hook *ZapHook) Write(lvl zapcore.Level, msg string, fields []zap.Field, caller *runtime.Frame) {
	if ce := hook.Logger.Check(lvl, msg); ce != nil {
		if caller != nil {
			ce.Caller = zapcore.NewEntryCaller(caller.PC, caller.File, caller.Line, caller.PC != 0)
		}
		ce.Write(fields...)
	}
}

func (hook *ZapHook) Levels() []logrus.Level {
	return logrus.AllLevels
}
