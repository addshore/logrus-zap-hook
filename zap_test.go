package logrus_zap_hook

import (
	"errors"
	"io"
	"runtime"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

const someLogMessage = "I am batman"
const someFieldKey = "Name"
const someFieldValue = "James Bond"
const someErrorMessage = "my martini is shaken"

func TestLogEntry(t *testing.T) {
	log, recordedLogs := newLogger()

	log.Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, recordedLogs.All()[0].Level, zapcore.InfoLevel)
}

func TestLogEntryWithField(t *testing.T) {
	log, recordedLogs := newLogger()

	log.WithField(someFieldKey, someFieldValue).Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, recordedLogs.All()[0].Level, zapcore.InfoLevel)
	assert.Equal(t, len(recordedLogs.All()[0].Context), 1)
	assert.Equal(t, recordedLogs.All()[0].Context[0].Key, someFieldKey)
	assert.Equal(t, recordedLogs.All()[0].Context[0].String, someFieldValue)
}

func TestLogEntryWithError(t *testing.T) {
	log, recordedLogs := newLogger()

	log.WithError(errors.New(someErrorMessage)).Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, recordedLogs.All()[0].Level, zapcore.InfoLevel)
	assert.Equal(t, len(recordedLogs.All()[0].Context), 1)
	assert.Equal(t, recordedLogs.All()[0].Context[0].Key, "error")
	assert.Equal(t, recordedLogs.All()[0].Context[0].Interface.(error).Error(), someErrorMessage)
}

func TestLogEntryWithCaller(t *testing.T) {
	log, recordedLogs := newLogger()
	log.ReportCaller = true

	log.Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, recordedLogs.All()[0].Level, zapcore.InfoLevel)
	// When ReportCaller is true, logrus reports its internal caller frame
	assert.True(t, recordedLogs.All()[0].Caller.File != "")
}

func TestLogEntryWithoutCaller(t *testing.T) {
	log, recordedLogs := newLogger()

	log.Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, recordedLogs.All()[0].Level, zapcore.InfoLevel)
	assert.NotEqual(t, recordedLogs.All()[0].Caller.File, getCurrentFile())
}

func TestLogEntryWithErrorAsString(t *testing.T) {
	log, recordedLogs := newLogger()

	log.WithField(logrus.ErrorKey, someErrorMessage).Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, len(recordedLogs.All()[0].Context), 1)
	assert.Equal(t, recordedLogs.All()[0].Context[0].Key, "error")
	assert.Equal(t, recordedLogs.All()[0].Context[0].String, someErrorMessage)
}

func TestLogEntryWithErrorAsOtherType(t *testing.T) {
	log, recordedLogs := newLogger()

	log.WithField(logrus.ErrorKey, 42).Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, len(recordedLogs.All()[0].Context), 1)
	assert.Equal(t, recordedLogs.All()[0].Context[0].Key, "error")
	assert.Equal(t, recordedLogs.All()[0].Context[0].Integer, int64(42))
}

func TestLogEntryWithErrorAsNil(t *testing.T) {
	log, recordedLogs := newLogger()

	log.WithField(logrus.ErrorKey, nil).Info(someLogMessage)

	assert.Equal(t, recordedLogs.Len(), 1)
	assert.Equal(t, recordedLogs.All()[0].Message, someLogMessage)
	assert.Equal(t, len(recordedLogs.All()[0].Context), 1)
	assert.Equal(t, recordedLogs.All()[0].Context[0].Key, "error")
	assert.Nil(t, recordedLogs.All()[0].Context[0].Interface)
}

func newLogger() (*logrus.Logger, *observer.ObservedLogs) {
	log := logrus.New()
	log.SetOutput(io.Discard)

	hook, recordedLogs := newTestHook()
	log.Hooks.Add(hook)

	return log, recordedLogs
}

func newTestHook() (*ZapHook, *observer.ObservedLogs) {
	core, recorded := observer.New(zapcore.InfoLevel)
	logger := zap.New(core)

	hook, _ := NewZapHook(logger)

	return hook, recorded
}

func getCurrentFile() string {
	_, file, _, _ := runtime.Caller(0)
	return file
}
