package a

import (
	"context"
	"log/slog"
)

func check(logger *slog.Logger) {
	slog.Info("starting server")
	slog.Info("запуск сервера") // want "сообщение лога должно быть только на английском языке"

	slog.Log(context.Background(), slog.LevelInfo, "request completed")
	slog.Log(context.Background(), slog.LevelInfo, "запрос завершен") // want "сообщение лога должно быть только на английском языке"

	logger.Error("failed to connect")
	logger.Error("ошибка подключения") // want "сообщение лога должно быть только на английском языке"

	const badConst = "ошибка из const"
	const goodConst = "const is ok"
	const badConcat = "ошибка " + "из конкатенации"
	const goodConcat = "concat " + "is ok"

	slog.Info(badConst) // want "сообщение лога должно быть только на английском языке"
	slog.Info(goodConst)
	slog.Info(badConcat) // want "сообщение лога должно быть только на английском языке"
	slog.Info(goodConcat)

	msg := "ошибка из переменной"
	slog.Info(msg)
}
