package alerts

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"go.uber.org/fx"
)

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
}

func New(_ Params) (Result, error) {
	return Result{
		AlertManager: &manager{},
	}, nil
}

func (m *manager) SendAlert(ctx context.Context, message string) error {
	// Use the existing send-alert.sh script
	cmd := exec.CommandContext(ctx, "./scripts/send-alert.sh", message)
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