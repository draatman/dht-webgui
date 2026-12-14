package alerts

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultScriptPath(t *testing.T) {
	t.Setenv(ScriptEnvVar, "")

	res, err := New(Params{})
	require.NoError(t, err)
	require.NotNil(t, res.AlertManager)

	m, ok := res.AlertManager.(*manager)
	require.True(t, ok)
	assert.Equal(t, DefaultAlertScript, m.scriptPath)
}

func TestNewOverridesScriptPath(t *testing.T) {
	t.Setenv(ScriptEnvVar, "/custom/alert.sh")

	res, err := New(Params{})
	require.NoError(t, err)

	m, ok := res.AlertManager.(*manager)
	require.True(t, ok)
	assert.Equal(t, "/custom/alert.sh", m.scriptPath)
}

func TestSendAlertMissingScript(t *testing.T) {
	// Point at a path that cannot be executed; SendAlert must surface an error.
	m := &manager{scriptPath: "/nonexistent/send-alert.sh"}

	err := m.SendAlert(context.Background(), "test")
	assert.Error(t, err)
}

func TestSendAlertWithFailingScript(t *testing.T) {
	// A real shell script that exits non-zero with a message on stderr.
	dir := t.TempDir()
	script := dir + "/fail-alert.sh"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho boom >&2\nexit 3\n"), 0o755))

	m := &manager{scriptPath: script}
	err := m.SendAlert(context.Background(), "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
}

func TestSendAlertSuccess(t *testing.T) {
	dir := t.TempDir()
	script := dir + "/ok-alert.sh"
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755))

	m := &manager{scriptPath: script}
	err := m.SendAlert(context.Background(), "test")
	assert.NoError(t, err)
}

func TestTriggerAlertFormatsDetails(t *testing.T) {
	dir := t.TempDir()
	script := dir + "/capture-alert.sh"
	// Write the received message to a file so we can assert on its contents.
	capture := dir + "/captured.txt"
	body := "#!/bin/sh\necho \"$1\" > " + capture + "\nexit 0\n"
	require.NoError(t, os.WriteFile(script, []byte(body), 0o755))

	m := &manager{scriptPath: script}
	err := m.TriggerAlert(context.Background(), "high-memory", map[string]interface{}{"used": "2GB", "limit": "1GB"})
	require.NoError(t, err)

	data, err := os.ReadFile(capture)
	require.NoError(t, err)
	msg := string(data)
	assert.Contains(t, msg, "bitmagnet alert: high-memory")
}
