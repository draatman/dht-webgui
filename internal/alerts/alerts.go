package alerts

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.uber.org/fx"
)

// DefaultAlertScript is the path looked up by SendAlert when no
// BITMAGNET_ALERT_SCRIPT override is set. It is defined here rather than
// hard-coded inside the manager so it can be overridden per deployment.
const DefaultAlertScript = "/usr/local/bin/send-alert.sh"

// ScriptEnvVar allows overriding the alert helper script path at runtime.
const ScriptEnvVar = "BITMAGNET_ALERT_SCRIPT"

type Params struct {
	fx.In
}

type Result struct {
	fx.Out
	AlertManager Manager
}

type Manager interface {
	SendAlert(ctx context.Context, message string) error
	TriggerAlert(ctx context.Context, alertType string, details map[string]interface{}) error
}

type manager struct {
	scriptPath string
}

func New(_ Params) (Result, error) {
	scriptPath := DefaultAlertScript
	if override := os.Getenv(ScriptEnvVar); override != "" {
		scriptPath = override
	}

	return Result{
		AlertManager: &manager{scriptPath: scriptPath},
	}, nil
}

func (m *manager) SendAlert(ctx context.Context, message string) error {
	// Use the send-alert.sh helper (Discord/Telegram/sendmail). The path is
	// resolved from BITMAGNET_ALERT_SCRIPT or falls back to an absolute path so
	// it works regardless of the process working directory.
	cmd := exec.CommandContext(ctx, m.scriptPath, message)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to send alert: %w (output: %s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (m *manager) TriggerAlert(ctx context.Context, alertType string, details map[string]interface{}) error {
	// Format the alert message with type and details
	message := fmt.Sprintf("bitmagnet alert: %s", alertType)

	if len(details) > 0 {
		detailStrs := make([]string, 0, len(details))
		for k, v := range details {
			detailStrs = append(detailStrs, fmt.Sprintf("%s=%v", k, v))
		}
		message += " (" + strings.Join(detailStrs, ", ") + ")"
	}

	return m.SendAlert(ctx, message)
}
