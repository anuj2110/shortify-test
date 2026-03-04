package logger

import (
	"log"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)


var Logger *zap.SugaredLogger

func Init() {
	var err error
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger,err := config.Build()
	if err!=nil{
		log.Fatalf("failed to initialize logger: %v",err)
	}
	Logger = logger.Sugar()
}