package logger

import (
	"go.uber.org/zap"
)

func NewLogger(level string) *zap.Logger {
	if level == "development" {
		return zap.Must(zap.NewDevelopment())
	}
	return zap.Must(zap.NewProduction())
}
