package a

import (
	"context"
	"log/slog"
)

func check(logger *slog.Logger, password, apiKey, token string) {
	slog.Info("user authenticated successfully")
	slog.Debug("api request completed")
	slog.Info("token validated")

	slog.Info("user password: " + password) // want "сообщение лога не должно содержать потенциально чувствительные данные"
	slog.Debug("api_key=" + apiKey)         // want "сообщение лога не должно содержать потенциально чувствительные данные"
	slog.Info("token: " + token)            // want "сообщение лога не должно содержать потенциально чувствительные данные"

	logger.Info("secret: " + token)                                 // want "сообщение лога не должно содержать потенциально чувствительные данные"
	slog.Log(context.Background(), slog.LevelInfo, "token: "+token) // want "сообщение лога не должно содержать потенциально чувствительные данные"

	const badConst = "api_key=hardcoded-value"
	const goodConst = "request completed"
	const badConcat = "password: " + "static-value"
	const goodConcat = "token validated"

	slog.Info(badConst) // want "сообщение лога не должно содержать потенциально чувствительные данные"
	slog.Info(goodConst)
	slog.Info(badConcat) // want "сообщение лога не должно содержать потенциально чувствительные данные"
	slog.Info(goodConcat)

	msg := "token: " + token
	slog.Info(msg)
}
