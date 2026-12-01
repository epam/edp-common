package mock

import (
	"errors"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
)

func TestNewLogr(t *testing.T) {
	t.Parallel()

	log := NewLogr()

	sink, ok := log.GetSink().(*Logger)
	assert.True(t, ok)
	assert.NotNil(t, sink)
}

func TestLogger_Info(t *testing.T) {
	t.Parallel()

	sink := &Logger{}
	log := logr.New(sink)

	assert.Nil(t, sink.InfoMessages())

	log.Info("first", "key", "value")
	log.WithName("child").WithValues("ignored", 1).V(1).Info("second")

	assert.Equal(t, map[string][]any{
		"first":  {"key", "value"},
		"second": nil,
	}, sink.InfoMessages())
}

func TestLogger_Error(t *testing.T) {
	t.Parallel()

	sink := &Logger{}
	log := logr.New(sink)

	assert.NoError(t, sink.LastError())

	errFirst := errors.New("first")
	errLast := errors.New("last")

	log.Error(errFirst, "first failed")
	log.WithName("child").Error(errLast, "last failed", "key", "value")

	assert.ErrorIs(t, sink.LastError(), errLast)
}

func TestLogger_Enabled(t *testing.T) {
	t.Parallel()

	sink := &Logger{}

	assert.True(t, sink.Enabled(0))
	assert.True(t, sink.Enabled(10))
}
