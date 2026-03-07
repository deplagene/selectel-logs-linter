package a

import (
	"context"
	"log/slog"
)

func check(logger *slog.Logger) {
	slog.Info("server started")
	slog.Info("server started!🚀")     // want "сообщение лога не должно содержать спецсимволы или эмодзи"
	slog.Info("connection failed!!!") // want "сообщение лога не должно содержать спецсимволы или эмодзи"

	slog.Log(context.Background(), slog.LevelInfo, "all good")
	slog.Log(context.Background(), slog.LevelInfo, "warning: something went wrong...") // want "сообщение лога не должно содержать спецсимволы или эмодзи"

	logger.Error("token validated")
	logger.Error("token: invalid") // want "сообщение лога не должно содержать спецсимволы или эмодзи"

	const badConst = "server started 🚀"
	const goodConst = "server started"
	const badConcat = "error" + "!!!"
	const goodConcat = "request" + " completed"

	slog.Info(badConst) // want "сообщение лога не должно содержать спецсимволы или эмодзи"
	slog.Info(goodConst)
	slog.Info(badConcat) // want "сообщение лога не должно содержать спецсимволы или эмодзи"
	slog.Info(goodConcat)

	msg := "bad message!"
	slog.Info(msg)
}
