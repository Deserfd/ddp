package logger

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Deserfd/ddp/internal/model"
)

type ActivationLogger struct {
	path string
}

func NewActivationLogger(path string) *ActivationLogger {
	return &ActivationLogger{path: path}
}

func (l *ActivationLogger) Log(event model.ActivationEvent) error {
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(event)
}
