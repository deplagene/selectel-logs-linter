package a

import (
	"context"
	"log/slog"
)

func check(logger *slog.Logger) {
	slog.Info("Started server") // want "сообщение лога должно начинаться со строчной буквы"
	slog.Info("started server")
	slog.Log(context.Background(), slog.LevelInfo, "Booting app") // want "сообщение лога должно начинаться со строчной буквы"
	slog.Log(context.Background(), slog.LevelInfo, "booting app")

	logger.Error("Failed to connect") // want "сообщение лога должно начинаться со строчной буквы"
	logger.Error("failed to connect")

	const badConst = "Started from const"
	const goodConst = "started from const"
	const badConcat = "Started " + "from concat"
	const goodConcat = "started " + "from concat"

	slog.Info(badConst)  // want "сообщение лога должно начинаться со строчной буквы"
	slog.Info(goodConst)
	slog.Info(badConcat) // want "сообщение лога должно начинаться со строчной буквы"
	slog.Info(goodConcat)

	msg := "Started via variable"
	slog.Info(msg)
}
