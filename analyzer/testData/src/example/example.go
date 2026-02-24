package example

import (
	"log/slog"

	"go.uber.org/zap"
)

func testSlog() {
	slog.Info("Hello world")    // want "must start with lowercase"
	slog.Info("привет мир")     // want "only English"
	slog.Info("error!!!")       // want "forbidden special"
	slog.Info("password=123")   // want "sensitive"
	slog.Info("normal message") // ok
}

func testZap() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logger.Info("Hello world")    // want "must start with lowercase"
	logger.Info("привет мир")     // want "only English"
	logger.Info("error!!!")       // want "forbidden special"
	logger.Info("password=123")   // want "sensitive"
	logger.Info("normal message") // ok
}

func testSugaredZap() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	sugar := logger.Sugar()

	sugar.Info("Hello world")    // want "must start with lowercase"
	sugar.Info("привет мир")     // want "only English"
	sugar.Info("error!!!")       // want "forbidden special"
	sugar.Info("password=123")   // want "sensitive"
	sugar.Info("normal message") // ok
}
